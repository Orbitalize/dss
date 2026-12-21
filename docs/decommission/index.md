# Decommission a DSS instance

Before its infrastructure is decommissioned, a DSS instance must gracefully leave the pool: otherwise its pool components are considered down permanently, leading to difficulty achieving quorum.

| Who | What |
| :--- | :--- |
| Leaving USS | Follows the [leaving instance checklist](leaving-instance.md). |
| Each remaining member | Follows the [pool member checklist](../coordinate/pool-member-when-leaving.md) when the leaving USS asks. |
| Single instance, with no other member | [Destroys the instance](destroy.md). |

The procedures to leave a pool, by datastore:

* [Leaving a CockroachDB pool](depooling-crdb.md)
* [Leaving a YugabyteDB pool](depooling-yugabyte.md)
* [Leaving a Raftstore pool](depooling-raft.md) (experimental)
