# 输血冷链传导断裂告警卡

将血库温度监控物联网数据和 HIS 输注执行记录关联，发现温度异常但血袋仍被输注的断裂事件，生成冷链传导卡标注责任节点。

## 项目概述

**核心功能**：实时监控输血冷链，检测温度异常与输注执行之间的断裂事件，生成可视化传导卡，标注责任节点（血库/运输/病区）。

**技术栈**：
- Golang（核心推理引擎 + API 服务）
- TypeScript/React（Web 前端）
- 企业微信卡片（告警推送）

**适用场景**：血库信息科、护理部、医务科、质控办

## 系统架构

```
IoT 温度传感器 → Golang 推理引擎 ← HIS 输注记录
                        ↓
              冷链传导卡 + API + WebUI
                        ↓
                企业微信机器人推送
```

## 核心模块

1. **IoT 数据接入**：从温度监控设备/平台读取实时数据
2. **HIS 数据接入**：从医院信息系统读取输注执行记录
3. **冷链关联推理引擎**：关联温度异常与输注事件，检测断裂
4. **冷链传导卡生成**：渲染温度曲线、断裂节点、责任提示
5. **API 服务**：提供告警查询、传导卡查询、统计接口
6. **Web 前端**：告警列表、传导卡详情、统计看板
7. **企业微信推送**：告警卡片消息推送到群机器人

## 快速开始

### 前置依赖

- Go >= 1.21
- Node.js >= 18
- npm >= 9

### 安装

```bash
# 克隆项目
git clone <repo>
cd blood-chain-sentinel

# 安装 Golang 依赖
go mod download

# 安装前端依赖
cd frontend
npm install
cd ..
```

### 配置

复制 `.env.example` 为 `.env`，根据实际情况填写：

```bash
cp .env.example .env
```

### 运行

```bash
# 启动 API 服务
go run cmd/server/main.go

# 启动前端开发服务器（另一个终端）
cd frontend
npm run dev
```

### 使用 CLI

```bash
# 查看告警列表
go run cmd/cli/main.go alerts --severity critical

# 查看血袋传导卡
go run cmd/cli/main.go card --bag-id BAG001

# 导出告警
go run cmd/cli/main.go export --format json --output alerts.json
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/alerts | 查询告警列表 |
| GET | /api/alerts/:id | 查询单个告警 |
| GET | /api/cards/:bag_id | 查询血袋传导卡 |
| GET | /api/stats | 查询统计数据 |
| POST | /api/query | 高级组合查询 |
| GET | /api/export/alerts | 导出告警（json/csv/pdf） |

## 命令行工具

```bash
# 告警列表
alerts --type chain_break --severity critical --date 2024-01-01

# 传导卡查询
card --bag-id BAG001

# 统计摘要
stats

# 导出
export --format json --output ./alerts.json
```

## 数据示例

示例数据位于 `data/` 目录：
- `sample_temperature_records.json`：温度监控数据
- `sample_transfusion_records.json`：输注执行记录
- `sample_blood_products.json`：血袋基本信息

## 温度阈值

| 血液成分 | 存储温度 | 单位 |
|---------|---------|------|
| 红细胞 | 2-6°C | °C |
| 血浆 | <-18°C | °C |
| 血小板 | 20-24°C | °C |

## 告警类型

- **CHAIN_BREAK**：冷链断裂（温度异常但血袋仍被输注）
- **UNDELIVERED**：血袋出库后超过阈值未执行（积压风险）
- **TEMPERATURE_ANOMALY**：温度异常（未到断裂程度）

## 项目结构

```
blood-chain-sentinel/
├── cmd/
│   ├── server/          # API 服务入口
│   └── cli/             # CLI 工具入口
├── internal/
│   ├── models/          # 数据模型
│   ├── engine/           # 推理引擎
│   ├── iot/              # IoT 数据接入
│   ├── his/              # HIS 数据接入
│   ├── bloodbank/        # 血库数据接入
│   ├── wx/               # 企业微信推送
│   ├── scheduler/       # 轮询调度
│   ├── store/            # 持久化
│   ├── sensitive/        # 数据脱敏
│   ├── exporter/         # 数据导出
│   └── config/           # 配置管理
├── data/                 # 示例数据
├── frontend/             # React 前端
├── go.mod
├── package.json
└── README.md
```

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