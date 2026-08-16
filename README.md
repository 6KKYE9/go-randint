# go-randint

脚本里想抽个数当随机延迟、随机端口、抽奖券号，又懒得写那几行 `rand.Seed` + `Intn`——而且 Go 的 `Intn` 是 `[0,n)` 半开区间，人直觉是「1 到 100」得自己加一减一，老记错。

这个工具直接给闭区间：

```bash
go-randint -min 1 -max 100        # 抽一个 1~100
go-randint -min 1 -max 49 -n 6    # 双色球式抽 6 个
go-randint -seed 42 -n 5          # 同种子结果可复现，方便调试
go-randint -min 1 -max 100 -n 10 -sort  # 抽完排好序
```

## 用法

```bash
go-randint [选项]
  -min 1     最小值（含）
  -max 100   最大值（含）
  -n 1       生成几个
  -seed 0    随机种子，0 表示用当前时间（每次不同）
  -sort      输出前升序排列
```

## 几个坑点

`RandInt` 故意做成闭区间 `[min, max]`，跟标准库 `Intn` 的半开区间区分开，命令行里不会算错边界。min 比 max 大也兜底交换，不会 panic。

种子为 0 时走时间源，每次结果不同；给了固定 seed，同样的参数永远出同样的序列，写测试或想复现某次抽奖时很有用。

## 当库用

`RandInt(r, min, max)` 闭区间，`RandIntN(r, n)` 半开，`RandChoice(r, items)` 随机挑，`RandInts(r, min, max, count)` 一批，`Sort(nums)` 排序。
