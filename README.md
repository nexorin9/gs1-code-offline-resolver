# GS1-Code-Offline-Resolver

耗材追溯码离线解析与实物对账工具

## 项目简介

在无网络病区或耗材仓库场景，通过扫描耗材追溯码（GS1）解析院内流通环节，与实物库存对账。纯规则引擎处理解析逻辑，Golang 实现高性能 CLI 工具，可离线运行，输出核对报告供信息科审计。弱 LLM 仅用于边缘的摘要说明。

## 功能特性

- **GS1-128 码解析**：支持 (01)GTIN、(10)批次号、(17)有效期、(21)序列号等 Application Identifier
- **GTIN 校验位验证**：Luhn 算法校验，确保数据合法
- **多格式数据加载**：支持 Excel (.xlsx/.xls) 和 CSV 格式
- **物资编码映射**：HIS 物资编码与 GS1 GTIN 双向映射
- **智能匹配引擎**：按 GTIN + 批次号 + 库位匹配，计算差异
- **时间窗差异检测**：归因到可能的字段/口径/时间窗问题
- **多种报告格式**：控制台彩色输出、CSV 导出、打印机回执

## 快速开始

### 安装

下载 Windows 二进制文件：

```powershell
# 请从 GitHub Release 页面下载最新版本
```

### 使用方法

```powershell
# 解析单个 GS1 码
gs1-code-offline-resolver.exe scan "(01)12345678901234(10)BATCH123(17)251231"

# 批量解析文件
gs1-code-offline-resolver.exe scan --file scan_records.csv

# 执行对账匹配
gs1-code-offline-resolver.exe match --scan scan.csv --inventory inventory.csv --mapping mapping.csv

# 生成报告
gs1-code-offline-resolver.exe report --input result.json --format console
gs1-code-offline-resolver.exe report --input result.json --format csv --output report.csv
```

## 命令参考

| 命令 | 说明 |
|------|------|
| `scan` | 解析 GS1 码 |
| `match` | 执行扫码记录与库存匹配 |
| `report` | 生成差异报告 |
| `health` | 健康检查 |
| `version` | 显示版本信息 |

## 配置文件

配置文件支持 YAML 格式，默认查找路径：
- `./config.yaml`
- `~/.gs1-resolver.yaml`

环境变量覆盖：`GS1_RESOLVER_LOG_LEVEL`, `GS1_RESOLVER_OUTPUT`

## 示例数据

示例数据位于 `examples/` 目录：
- `sample_scan_records.csv` - 扫码记录示例
- `sample_inventory.csv` - 库存台账示例
- `sample_mapping.csv` - 物资编码映射表
- `sample_config.yaml` - 配置文件示例

## 输出说明

### 差异类型

| 类型 | 说明 |
|------|------|
| MISSING | 缺少记录 - 扫码有但库存无 |
| BATCH_MISMATCH | 批次号不匹配 |
| QUANTITY_DIFF | 数量差异 |
| LOCATION_DIFF | 位置差异 |
| NORMAL | 正常匹配 |

### 时间窗差异归因

- 系统延迟
- 手工补录
- 跨系统时间戳不同步

## 技术栈

- Golang 1.21+
- 纯规则引擎（无 LLM 依赖核心路径）
- excelize（Excel 处理）
- cobra（CLI 框架）

## 目录结构

```
gs1-code-offline-resolver/
├── cmd/              # CLI 命令
├── internal/
│   ├── config/       # 配置管理
│   ├── loader/       # 数据加载
│   ├── logger/       # 日志系统
│   ├── mapper/       # 物资编码映射
│   ├── matcher/      # 匹配引擎
│   ├── parser/       # GS1 解析器
│   └── report/       # 报告生成
├── examples/         # 示例数据
├── main.go           # 程序入口
└── README.md
```

## 常见问题

**Q: 支持哪些 GS1 码格式？**
A: 支持 GS1-128、EAN-13、UPC-A 等主流格式。

**Q: 如何处理编码问题？**
A: 自动检测 UTF-8 和 GBK 编码。

**Q: 是否支持网络环境？**
A: 设计为离线运行，无需网络连接。

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |