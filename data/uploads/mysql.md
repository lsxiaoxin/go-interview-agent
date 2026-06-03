# MySQL 索引

MySQL InnoDB 常用 B+ 树索引。B+ 树的非叶子节点只存索引键和指针，叶子节点保存完整数据或者主键值，因此树高较低，范围查询也比较高效。

聚簇索引的叶子节点保存整行数据，通常就是主键索引。普通二级索引的叶子节点保存主键值，所以通过二级索引查到主键后，如果还需要其他字段，可能需要回表查询。

# MySQL 事务隔离级别

MySQL 常见隔离级别包括读未提交、读已提交、可重复读和串行化。InnoDB 默认使用可重复读，并通过 MVCC 解决大多数一致性读问题。

MVCC 会为数据版本维护事务可见性信息。普通 select 可以基于 Read View 读取符合当前事务可见性的历史版本，从而减少读写冲突。

# MySQL Explain

Explain 可以查看 SQL 的执行计划。面试中重点关注 type、key、rows、Extra 等字段。type 越接近 const、ref、range 通常越好，rows 表示预计扫描行数，Extra 里如果出现 Using filesort 或 Using temporary，通常需要进一步分析。
