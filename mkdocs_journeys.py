"""Checks the user journeys of docs/journeys.yml.

A value name is either a Terraform variable or output (described in TFVARS.gen.md)
or a value declared in docs/values.yml, which must not repeat a Terraform name.

For each page listed in a journey:
- front matter has `kind` and `applies_to`, whose values are journey names of
  docs/journeys.yml or options from APPLIES_TO_OPTIONS;
- every name in its `inputs` / `outputs` boxes is a known value name;
- each tab set using a standard label lists every option of its group, in order
For each journey: every input of a page is an output of an earlier page.
Pages not listed in any journey are not checked.

Problems are logged as warnings, so `mkdocs build --strict` (make check-docs) fails.

It also fills each page whose front matter has `checklist: <journey>` with the pages of
that journey, in order, as a task list. Pages not written yet (commented out) point to
the pooling pages until they exist.

At the end of each page listed in a journey, it adds a "Next step" section: one tab per
journey that includes the page, linking to the next page of that journey, or back to the
journey's checklist after its last page. The tab labels are the journey names, so with
`content.tabs.link` the role a reader picks stays selected on every page.
"""

import glob
import logging
import os
import re

import yaml

log = logging.getLogger("mkdocs.hooks.journeys")

KINDS = {"procedure", "background", "reference"}
# Besides the journey names of docs/journeys.yml.
APPLIES_TO_OPTIONS = {
    "all",
    "cockroachdb",
    "yugabytedb",
    "raftstore",
    "helm",
    "tanka",
    "aws",
    "google-cloud",
    "existing-cluster",
    "minikube",
}
TAB_GROUPS = [
    ["CockroachDB", "YugabyteDB", "Raftstore"],
    ["Helm", "Tanka"],
    ["AWS", "Google Cloud", "Existing cluster", "Minikube"],
]
TERRAFORM_MODULES = "deploy/infrastructure/modules/terraform-*-dss"

_FRONT_MATTER = re.compile(r"\A---\n(.*?)\n---\n", re.S)
_BOX = re.compile(r"^[!?]{3}\+? (inputs|outputs)\b.*\n((?:[ \t]*\n| {4}.*\n)*)", re.M)
_NAME = re.compile(r"^ {4}[-*] `([a-z0-9_]+)`", re.M)
_TAB = re.compile(r"^(\s*)=== \"(.+)\"")
_JOURNEY = re.compile(r"^  ([a-z0-9-]+):\s*$")
_STEP = re.compile(r"^\s+(#\s*)?-\s+(\S+\.md)")
_TITLE = re.compile(r"^# (.+)$", re.M)
_NEXT_LINE = re.compile(r"^\s*Next: ", re.M)
_TERRAFORM_NAME = re.compile(r'^(?:variable|output) "([a-z0-9_]+)"', re.M)


def _load_yaml(path):
    if not os.path.exists(path):
        return {}
    with open(path, encoding="utf-8") as f:
        return yaml.safe_load(f) or {}


def _terraform_names(repo):
    """Variables and outputs of every Terraform module."""
    names = set()
    for module in glob.glob(os.path.join(repo, TERRAFORM_MODULES)):
        for file in ("variables.gen.tf", "output.tf"):
            path = os.path.join(module, file)
            if os.path.exists(path):
                with open(path, encoding="utf-8") as f:
                    names |= set(_TERRAFORM_NAME.findall(f.read()))
    return names


def _journey_steps(path):
    """Returns {journey: [(page, written)]}, including the commented-out pages."""
    journeys, current = {}, None
    with open(path, encoding="utf-8") as f:
        for line in f:
            m = _JOURNEY.match(line)
            if m:
                current = journeys.setdefault(m.group(1), [])
                continue
            m = _STEP.match(line)
            if m and current is not None:
                current.append((m.group(2), not m.group(1)))
    return journeys


def _checklist(docs, journey, steps, here):
    """The checklist of a journey, for the page at `here` (relative to docs/)."""
    base = os.path.dirname(here)
    lines = [
        f"# Checklist: {journey.replace('-', ' ')}",
        "",
        "Follow the steps in order and tick each one when it is done. "
        "Each step lists what it needs before you start and what it gives.",
        "",
    ]
    for page, written in steps:
        if written:
            with open(os.path.join(docs, page), encoding="utf-8") as f:
                m = _TITLE.search(f.read())
            lines.append(
                f"- [ ] [{m.group(1) if m else page}]({os.path.relpath(page, base)})"
            )
        else:
            lines.append(
                f"- [ ] Not written yet: follow the [pooling pages]({os.path.relpath('coordinate/index.md', base)})."
            )
    return "\n".join(lines) + "\n"


def _label(journey):
    return journey.replace("-", " ").capitalize()


def _title(docs, page):
    with open(os.path.join(docs, page), encoding="utf-8") as f:
        m = _TITLE.search(f.read())
    return m.group(1) if m else page


def _checklist_pages(docs):
    """{journey: path of its checklist page}, from `checklist:` front matters."""
    pages = {}
    for path in glob.glob(os.path.join(docs, "**", "*.md"), recursive=True):
        with open(path, encoding="utf-8") as f:
            m = _FRONT_MATTER.match(f.read())
        meta = (yaml.safe_load(m.group(1)) if m else None) or {}
        if isinstance(meta, dict) and meta.get("checklist"):
            pages[meta["checklist"]] = os.path.relpath(path, docs)
    return pages


def _next_steps(docs, here, journeys):
    """The "Next step" section of the page at `here`, or "" if in no journey."""
    base = os.path.dirname(here)
    checklists = _checklist_pages(docs)
    tabs = []
    for journey, steps in journeys.items():
        pages = [page for page, written in steps if written]
        if here not in pages:
            continue
        i = pages.index(here)
        if i + 1 < len(pages):
            target = pages[i + 1]
            text = f"Next: [{_title(docs, target)}]({os.path.relpath(target, base)})."
        else:
            checklist = checklists.get(journey)
            back = (
                f" Back to the [checklist]({os.path.relpath(checklist, base)})."
                if checklist
                else ""
            )
            text = f"This is the last step of this checklist.{back}"
        tabs.append(f'=== "{_label(journey)}"\n    {text}\n')
    if not tabs:
        return ""
    return "\n\n## Next step\n\n" + "\n".join(tabs)


def on_page_markdown(markdown, page, config, **kwargs):
    """Fills checklist pages, and adds the next steps to journey pages."""
    docs = config["docs_dir"]
    path = os.path.join(docs, "journeys.yml")
    if not os.path.exists(path):
        return markdown
    journeys = _journey_steps(path)
    journey = page.meta.get("checklist")
    if journey:
        steps = journeys.get(journey)
        if steps is None:
            log.warning(
                f"{page.file.src_uri}: `{journey}` is not a journey of docs/journeys.yml."
            )
            return markdown
        return _checklist(docs, journey, steps, page.file.src_uri)
    return markdown.rstrip("\n") + _next_steps(docs, page.file.src_uri, journeys) + "\n"


def _tab_sets(text):
    """Yields the labels of each top-level tab set, in order."""
    labels, indent = [], None
    for line in text.splitlines():
        m = _TAB.match(line)
        if m and indent in (None, len(m.group(1))):
            labels.append(m.group(2))
            indent = len(m.group(1))
        elif (
            line.strip()
            and indent is not None
            and len(line) - len(line.lstrip()) <= indent
        ):
            yield labels
            labels, indent = [], None
    if labels:
        yield labels


def _check_page(page, text, known, applies_to_allowed):
    """Returns the (inputs, outputs) of a page, logging its problems."""
    m = _FRONT_MATTER.match(text)
    meta = (yaml.safe_load(m.group(1)) if m else None) or {}
    if meta.get("kind") not in KINDS:
        log.warning(
            f"{page}: front matter needs `kind:` set to one of {sorted(KINDS)}."
        )
    applies_to = meta.get("applies_to") or []
    if not applies_to or set(applies_to) - applies_to_allowed:
        log.warning(
            f"{page}: front matter needs `applies_to:` with values from {sorted(applies_to_allowed)}."
        )

    if _NEXT_LINE.search(text):
        log.warning(
            f"{page}: remove the `Next:` line; the next step of each journey is generated."
        )

    boxes = {"inputs": set(), "outputs": set()}
    for kind, body in _BOX.findall(text):
        boxes[kind] |= set(_NAME.findall(body))
    for name in sorted((boxes["inputs"] | boxes["outputs"]) - known):
        log.warning(
            f"{page}: `{name}` is neither a Terraform variable or output nor declared in "
            "docs/values.yml: fix the name, or declare it in docs/values.yml."
        )

    for labels in _tab_sets(text):
        for group in TAB_GROUPS:
            if set(labels) & set(group) and labels != group:
                log.warning(
                    f"{page}: tabs {labels} should be exactly {group}, in this order."
                )
    return boxes["inputs"], boxes["outputs"]


def on_pre_build(config, **kwargs):
    docs = config["docs_dir"]
    journeys = _load_yaml(os.path.join(docs, "journeys.yml")).get("journeys") or {}
    values = _load_yaml(os.path.join(docs, "values.yml")).get("values") or {}

    terraform = _terraform_names(os.path.dirname(config["config_file_path"]))
    for name in sorted(values.keys() & terraform):
        log.warning(
            f"docs/values.yml: `{name}` is a Terraform name, described in TFVARS.gen.md: "
            "remove it from docs/values.yml."
        )
    known = terraform | values.keys()
    applies_to_allowed = APPLIES_TO_OPTIONS | journeys.keys()

    pages = {}
    for page in sorted({p for steps in journeys.values() for p in steps or []}):
        path = os.path.join(docs, page)
        if not os.path.exists(path):
            log.warning(f"docs/journeys.yml lists {page}, which does not exist.")
            continue
        with open(path, encoding="utf-8") as f:
            pages[page] = _check_page(page, f.read(), known, applies_to_allowed)

    for role, steps in journeys.items():
        available = set()
        for page in steps or []:
            inputs, outputs = pages.get(page, (set(), set()))
            for name in sorted(inputs - available):
                log.warning(
                    f"{page} needs `{name}`, which no earlier page in '{role}' produces: "
                    f"add a step before it, or list `{name}` in the outputs of an earlier page."
                )
            available |= outputs
