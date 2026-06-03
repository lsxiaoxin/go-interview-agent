# Go Goroutine

Goroutine 是 Go 语言里的轻量级并发执行单元，由 Go runtime 调度。相比操作系统线程，goroutine 创建和切换成本更低，适合处理大量并发任务。

Go 调度器可以简单理解为 G、M、P 模型。G 表示 goroutine，M 表示操作系统线程，P 表示处理器上下文。P 持有可运行的 G 队列，M 绑定 P 后执行 G。

# Go Channel

Channel 用于 goroutine 之间通信。无缓冲 channel 发送和接收必须同时准备好，因此可以用于同步；有缓冲 channel 在缓冲区未满时发送不会阻塞，在缓冲区为空时接收会阻塞。

使用 channel 时要注意关闭时机。通常由发送方关闭 channel，接收方可以通过第二个返回值判断 channel 是否已经关闭。

# Go GC

Go 的垃圾回收主要使用并发三色标记。它会把对象分成白色、灰色和黑色，通过标记可达对象来判断哪些对象可以回收。

Go GC 的目标是在保证吞吐量的同时尽量降低 STW 时间。面试回答时可以说明 Go 的 GC 是并发执行的，但仍然会有短暂 STW 阶段，例如初始标记和重新标记。
