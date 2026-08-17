# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

touch 这条命令一跑就崩，一个字都没来得及打。belfry touch -method plain-bob-minor -plan p- 直接 panic: runtime error: invalid memory address or nil pointer dereference，signal 0xc0000005 addr=0x0，堆栈从上往下是 Belfry/internal/touch.Touch.Name 在 touch.go:144、Belfry/internal/touch.Touch.Describe 在 touch.go:204、Belfry/internal/cli.runTouch 在 cli.go:738、cli.Run 在 cli.go:88、main.main，退出码 2。注意 Describe 那一帧打出来的第一个字段是 0x0。不带计划的 belfry touch -method plain-bob-minor 崩在完全一样的位置，堆栈一模一样。别的命令全都好：belfry search -method plain-bob-minor -length 2 正常打出 9 个计划、5 个可用、shortest 是 the plan ssssss 的 72 变 6 个 lead，退出码 0；belfry truth -method plain-bob-minor -plan p- 正常打出 120 行、120 个不同的行、true yes、comes round yes；belfry report -method plain-bob-minor 的十二行全都在，包括 changes in the touch p- 为 120 与 the touch p- is true 为 yes；belfry course、line、notation、music、methods、row 也全部正常。也就是说敲这段 touch 本身没有问题，行数、真性、来回 rounds、音乐统计全都算得出来，出问题的只是问这段 touch 是照哪个方法敲的、在几个铃上、一个 lead 有多少变。退出码 2 在这个工具里本来表示跑通了但什么都没找到，日志里只剩一段堆栈，排查时很容易被带偏。先不要修改代码。请调查为什么 touch 这条命令会空指针崩溃，给出可核验证据、完整因果链，并定位具体 Go 文件和符号。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-119
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-119.git
- parent SHA：b224fac0cebd1260ccfdedf9f696d751395435be

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-119.git bug-repro
cd bug-repro
git checkout --detach b224fac0cebd1260ccfdedf9f696d751395435be
go test ./internal/touch -run "^TestComposedTouchKnowsItsMethod$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/touch -run "^TestComposedTouchKnowsItsMethod$" -count=1 -v
=== RUN   TestComposedTouchKnowsItsMethod
--- FAIL: TestComposedTouchKnowsItsMethod (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x8 pc=0x50eea0]

goroutine 18 [running]:
testing.tRunner.func1.2({0x52ac60, 0x64e700})
	/usr/local/go/src/testing/testing.go:1631 +0x24a
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x377
panic({0x52ac60?, 0x64e700?})
	/usr/local/go/src/runtime/panic.go:770 +0x132
Belfry/internal/touch.Touch.Name(...)
	/app/internal/touch/touch.go:144
Belfry/internal/touch.TestComposedTouchKnowsItsMethod(0xc0000d04e0)
	/app/internal/touch/knows_its_method_test.go:17 +0x1c0
testing.tRunner(0xc0000d04e0, 0x559ae0)
	/usr/local/go/src/testing/testing.go:1689 +0xfb
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x390
FAIL	Belfry/internal/touch	0.005s
FAIL

```

stderr：

```text
warning: internal/touch/knows_its_method_test.go has type 100755, expected 100644
warning: internal/touch/knows_its_method_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/touch -run "^TestComposedTouchKnowsItsMethod$" -count=1 -v
=== RUN   TestComposedTouchKnowsItsMethod
--- FAIL: TestComposedTouchKnowsItsMethod (0.01s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x8 pc=0x115ed0]

goroutine 20 [running]:
testing.tRunner.func1.2({0x135b60, 0x2637e0})
	/usr/local/go/src/testing/testing.go:1631 +0x1c4
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x33c
panic({0x135b60?, 0x2637e0?})
	/usr/local/go/src/runtime/panic.go:770 +0x124
Belfry/internal/touch.Touch.Name(...)
	/app/internal/touch/touch.go:144
Belfry/internal/touch.TestComposedTouchKnowsItsMethod(0x40000c04e0)
	/app/internal/touch/knows_its_method_test.go:17 +0x170
testing.tRunner(0x40000c04e0, 0x1649d8)
	/usr/local/go/src/testing/testing.go:1689 +0xec
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x318
FAIL	Belfry/internal/touch	0.178s
FAIL

```

stderr：

```text
warning: internal/touch/knows_its_method_test.go has type 100755, expected 100644
warning: internal/touch/knows_its_method_test.go has type 100755, expected 100644

```

## 通过条件

定位 internal/touch/touch.go 的 Compose 里构造返回值的那几行，说明它新建 Touch 时只填了 Plan、Rows 与 LeadHeads，没有把 method 这个未导出字段设成它刚刚收到的那个方法，于是返回的 Touch 的 method 是一个 nil 的 *method.Method；说明 Touch 的方法分成两类：Length、Leads、ComesRound、IsTrue、CallCounts、CalledLeads、PlanString、Summarise、Music 只用 Rows 与 Plan 这些导出字段，所以行数、真性、来回 rounds 与音乐统计都算得对；而 Name、Stage、LeadLength 与 Method 直接读 t.method，Describe 又调用 Name 与 Stage，这四个加一个都会碰到 nil；说明崩溃点是 Touch.Name 对 nil 指针取 Name 字段，堆栈顶端因此落在 touch.Touch.Name（touch.go:144），下一层是被内联展开的 Touch.Describe（touch.go:204），再下一层是 cli.runTouch（cli.go:738）、cli.Run（cli.go:88）与 main.main，Describe 那一帧打出的第一个字段是 0x0 正是这个 nil 指针，Go 运行时的 panic 让进程以退出码 2 结束；说明为什么 runTouch 在打印任何一行之前就崩（它的第一句就是把 Describe 的结果写出去），而 truth、music 与 report 这三条也会构造 touch 的命令都不受影响（它们只用 PlanString、Rows、Length 与 IsTrue），search 也只用 PlanString、Length、Leads、IsTrue 与 ComesRound；说明正确行为是让敲出来的 touch 继续持有它是照哪个方法敲的，使 Name、Stage、LeadLength、Method 与 Describe 都能回答；有可核验证据且目标仓库零改动；本题的校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成，结论可用同一环境复核。
