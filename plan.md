# Go 学习计划

目标：从入门到能独立写小程序，并掌握接口、错误处理和并发。

当前进度：第 1–5 课已完成，下一课进入第 6 课（包、模块和测试）。

## 第 1 课：程序结构、变量和基本类型

- `package main`、`func main()`、`import`
- `:=` 和 `var`
- `string`、`int`、`float64`、`bool`
- 不同类型不能直接混算，未使用的变量会编译失败

状态：已完成。

## 第 2 课：函数、if 和 for

- 函数的参数、返回值，以及多个返回值
- `if` / `else`，以及 `if` 里的短语句
- `for` 的三种写法：计数循环、条件循环、无限循环

练习：写 `sumTo(n int) int` 和 `printSum(n int)`，计算 1 加到 `n` 并处理 `n < 1` 的情况。

状态：已完成。

## 第 3 课：数组、切片和 map

- 数组和切片的区别
- `append`、切片长度和容量
- `map` 的增删查，以及判断键是否存在
- `range` 遍历

练习：`sumAll`、`maxNum`（含空切片判断）、`countWords` 词频统计。

状态：已完成。

## 第 4 课：结构体和方法

- `struct` 定义和初始化
- 值接收者和指针接收者
- 用组合（结构体嵌入）代替继承

练习：`Student`、`IsFinished`、`AddTime`（指针接收者）、嵌入 `Student` 的 `GoStudent` 与 `NextLesson`。

状态：已完成。

## 第 5 课：接口和错误处理

- 接口是一组方法
- 小接口，例如 `error`
- 返回 `error`，用 `if err != nil` 处理
- 自己定义错误、`%w` 包装与 `errors.Is`

练习：`Learner` 接口与 `Task`、`divide` 除零错误处理、`ErrDivideByZero` 与 `errors.Is`。

状态：已完成。

## 第 6 课：包、模块和测试

- `go mod init`
- 拆分自己的包
- `go test` 和表格驱动测试
- `gofmt`

状态：下一课。

## 第 7 课：并发

- `goroutine`
- `channel` 的发送和接收
- `select`
- 用 `sync.WaitGroup` 等待一组任务结束
- 常见错误：泄漏的 goroutine、对已关闭 channel 的误用

## 第 8 课：标准库小项目

用标准库做一个完整的小程序，把前面的内容串起来。候选：命令行待办清单，支持添加、列出、完成，并保存到文件。

内容包括：

- 读写文件
- 解析命令行参数
- 用结构体组织数据
- 返回并处理错误
- 补上测试

## 之后可以继续看的内容

- 泛型
- `context`
- HTTP 服务
- 性能和逃逸分析