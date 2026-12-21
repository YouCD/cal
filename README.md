# Cal - 日历小工具

一个终端与 [Waybar](https://github.com/Alexays/Waybar) 两用的日历工具：在终端直接查看彩色月历，或挂到 Waybar 悬停显示，支持农历、法定节假日与自定义纪念日。

![截图](doc/image/1.png)

## 功能特性

- **实时时间**：工具栏显示 `周五 09:16:03`，可用 `-d` 追加日期
- **月历 Tooltip**：显示月份标题、农历干支、星期表头、日期与农历/节气/节日，今天高亮
- **法定节假日**：放假红色标记、补班灰色标记
- **自定义纪念日**：通过 `holiday.yaml` 配置生日、纪念日等，自动显示倒计时
- **翻月切换**：支持 `next` / `prev` / `today` 子命令
- **跨平台**：纯 Go 编写，静态编译，支持 amd64 / arm64

## 安装

### go install

```bash
go install github.com/YouCD/cal@latest
```

### 编译

```bash
go build -o cal .
```

或者从 [GitHub Releases](https://github.com/YouCD/cal/releases) 下载预编译二进制。

### Waybar 配置

```jsonc
"custom/cal": {
    "exec": "/path/to/cal",
    "interval": 1,
    "tooltip": true,
    "on-click": "/path/to/cal next",
    "on-click-right": "/path/to/cal prev",
    "on-click-middle": "/path/to/cal today"
}
```

点击左键切换到下月、右键回到上月、中键回到本月（当前年月保存在 `~/.cache/waybar-cal`）。

## 命令行参数

| 参数 | 说明 |
| --- | --- |
| `-d`, `--date` | 时间后追加显示日期，如 `周五 09:16:03 08-14` |
| `-t`, `--term` | 强制终端模式，输出彩色月历文本 |
| `-j`, `--json` | 强制 JSON 模式（Waybar 输出格式） |
| `-h`, `--help` | 显示命令帮助 |
| `next` | 切换到下个月 |
| `prev` | 切换到上个月 |
| `today` | 回到当前月 |
| `<month> <year>` | 显示指定年月，如 `cal 1 2026` |

## 终端（CLI）模式

除 Waybar 外，也可直接在终端查看日历。程序会自动检测输出是否为终端：

![终端效果](doc/image/2.png)

- **终端运行**：自动显示彩色月历（今天高亮、周末/放假红色、补班灰色）
- **Waybar / 管道调用**：自动输出 JSON，无需改动现有配置
- 也可用 `-t` 强制终端模式、`-j` 强制 JSON 模式

```bash
$ cal              # 终端里直接看月历
$ cal next         # 翻到下个月
$ cal -j           # 输出 Waybar JSON
```

## 自定义纪念日

在 `~/.config/cal/holiday.yaml` 创建配置文件，参考 [holiday.example.yaml](holiday.example.yaml)：

```yaml
font: "Noto Sans CJK SC"   # Waybar 日历渲染字体（可选）

events:
  - name: 小柚子
    remark: 生日
    month: 1
    day: 27
    lunar: true

  - name: 小柚子妈妈
    remark: 结婚纪念
    month: 1
    day: 17
    lunar: false
```

### 字段说明

`font`（可选）：Waybar tooltip 日历的显示字体，默认 `Noto Sans CJK SC`，可改为你已安装的字体（如 `Sarasa Gothic SC`、`WenQuanYi Micro Hei`）。

`events` 为纪念日列表：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `name` | string | 是 | 纪念日名称，如「小柚子」 |
| `remark` | string | 否 | 备注，如「生日」，会拼接在名称后 |
| `month` | int | 是 | 月份（1-12） |
| `day` | int | 是 | 日（1-31） |
| `lunar` | bool | 是 | `true` 表示农历日期，`false` 表示公历日期 |

> 配置读取自 `~/.config/cal/holiday.yaml`；`holiday.yaml` 已在 `.gitignore` 中忽略，避免提交个人纪念日信息；团队共享的配置请复制到 `holiday.example.yaml`。

配置生效后，日历 tooltip 底部会显示距离下一个纪念日的倒计时，例如：

```
距离七夕节(08/19)还有5天
```

## 致谢

- [Waybar](https://github.com/Alexays/Waybar) - 状态栏
- [lunar-go](https://github.com/6tail/lunar-go) - 农历与节气计算
