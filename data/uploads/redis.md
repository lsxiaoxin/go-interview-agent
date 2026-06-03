# Redis 主从复制

Redis 主从复制分为全量同步和增量同步。

从库第一次连接主库时，会发送同步请求。主库生成 RDB 快照并发送给从库，同时把期间新增的写命令缓存起来。从库加载 RDB 后，主库再把缓存的增量命令发送给从库。

后续主从之间建立长连接，主库收到写命令后会同步给从库。如果短暂断线，从库重连时会携带 replication id 和 offset，请求部分同步。如果主库复制积压缓冲区里还有对应数据，就走增量同步，否则重新全量同步。

# Redis 哨兵机制

Sentinel 会周期性监控 master、replica 和其他 Sentinel。单个 Sentinel 认为 master 不可达时，会标记主观下线；达到 quorum 后，会形成客观下线。随后 Sentinel 之间选举 leader，由 leader 选择合适的 replica 提升为新 master。

# Redis Cluster

Redis Cluster 将 key 空间划分为 16384 个 hash slot，每个 master 负责一部分 slot。客户端根据 key 计算 CRC16 后对 16384 取模，得到对应 slot，再路由到负责该 slot 的节点。
