# 科室耗材消耗审计与会签流转系统

## 项目简介

三向数据归因引擎 + 多角色会签状态机 + Web界面，用于解决科室耗材消耗的审计与会签问题。

## 功能特性

- **三向数据归因引擎**：HIS/HRP/二级库三通道数据对比，自动识别差异类型（领用未消耗/计费错误/盘点差异/退库未处理）
- **多角色会签状态机**：支持待提交→科室已确认→医保已会签→财务已复核状态流转
- **Web界面**：差异台账展示、审计报告、会签确认、异议申诉
- **PDF报告生成**：纯Go实现，无需外部依赖
- **CSV台账导出**：支持Excel打开的UTF-8 BOM格式
- **企业微信Webhook通知**：会签状态变更自动推送

## 技术架构

- **后端**：Golang（数据归因引擎、PDF生成、CLI）
- **前端**：TypeScript + 原生HTML/CSS/JS（无外部框架依赖）
- **数据通道**：JSON文件在Go与TS之间传递

## 快速开始

### 前提条件

- Go 1.21+
- Node.js 18+

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd consumable-audit-cosign

# 安装Go依赖
go mod tidy

# 安装Node依赖
npm install

# 安装TypeScript
npm install -D typescript ts-node @types/node
```

### 生成样例数据

```bash
go run src/data/mock_data.go
```

### 运行归因分析

```bash
go run src/main.go \
  --his-csv data/his_consume_sample.csv \
  --hrp-csv data/hrp_out_sample.csv \
  --dept-csv data/dept_stock_sample.csv \
  --mapper-csv data/mapper_sample.csv \
  --output-json output/attribution_result.json
```

### 启动Web服务

```bash
npx tsc
node dist/cosign/server.js
```

访问 http://127.0.0.1:8080

## 目录结构

```
consumable-audit-cosign/
├── src/
│   ├── data/           # 数据解析与映射
│   ├── engine/         # 三向比对与归因引擎
│   ├── output/         # PDF与CSV输出
│   └── cosign/         # 会签状态机与Web
├── data/               # 样例数据
├── output/             # 归因结果输出
└── README.md
```

## 配置说明

### 环境变量

- `PORT`: Web服务端口（默认8080）
- `WEBHOOK_URL`: 企业微信Webhook地址
- `PILOT_MODE_ENABLED`: 是否启用科室试点模式（true/false，默认true）
- `PILOT_DEPT_IDS`: 试点科室ID列表，逗号分隔（如：DEPT001,DEPT002）

### 科室试点模式

支持仅对特定科室开启会签流程，非试点科室仅展示审计报告不开启会签流程。

**配置示例**：

```bash
# 仅 DEPT001 和 DEPT002 开启会签流程
export PILOT_MODE_ENABLED=true
export PILOT_DEPT_IDS=DEPT001,DEPT002

# 禁用试点模式，所有科室开启会签流程
export PILOT_MODE_ENABLED=false
```

**API 端点**：

- `GET /cosign/pilot-status` - 获取当前试点模式配置
- `GET /cosign/pilot-depts` - 获取试点科室列表

## 演示路径

1. 生成样例数据：`go run src/data/mock_data.go`
2. 运行归因分析：见上述命令
3. 启动Web服务：`node dist/cosign/server.js`
4. 访问 http://127.0.0.1:8080 查看差异台账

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