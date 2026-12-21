# Coordinate a pool

When an instance joins a pool, the joining USS and the existing members act in turn:

| Who | What |
| :--- | :--- |
| Joining USS | Follows the [joining instance checklist](../deploy/joining-instance.md). |
| Each existing member | Follows the [pool member checklist](pool-member-when-joining.md) when the joining USS asks. |
| Initial instance | [Shares the pool information](share-pool-info.md) with a USS that wants to join. |

The pooling procedures by datastore, from the previous structure of these pages:

- [CockroachDB pooling](./crdb.md)
- [YugabyteDB pooling](./yugabyte.md)
- [Raftstore pooling](./raft.md) (experimental)

See [pooling background](../background/pooling.md) for a conceptual overview.
