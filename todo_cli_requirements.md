# Todo CLI 需求文档

## 1. 项目名称
Todo CLI

## 2. 项目背景
本项目是一个基于 Go 开发的命令行待办事项管理工具，用于帮助开发者通过一个小而完整的工程项目，练习 Go 的基础工程能力，包括：

- package 组织
- 命令行参数解析
- 业务逻辑分层
- 文件持久化
- 错误处理
- 配置管理
- 日志
- 单元测试

该项目的重点不是业务复杂度，而是通过一个简单、闭环的系统建立工程感。

## 3. 项目目标
通过实现一个可用的 Todo CLI 工具，达到以下学习目标：

1. 理解 CLI 程序的基本结构
2. 学会按层组织 Go 项目
3. 练习错误返回与错误包装
4. 学会使用本地文件进行持久化
5. 学会把“命令解析”和“业务逻辑”分离
6. 学会为核心逻辑编写测试
7. 为后续 Web API / Gateway / Queue 项目打基础

## 4. 项目范围

### 4.1 本期包含功能
- 新增待办事项
- 查看待办事项列表
- 标记待办事项为已完成
- 删除待办事项
- 根据关键词搜索待办事项
- 本地持久化存储（JSON 文件）

### 4.2 本期不包含功能
- 用户系统
- 云端同步
- 多人协作
- 图形界面
- 数据库存储
- 复杂权限管理

## 5. 用户画像
本项目的主要使用者是开发者本人。
使用场景是在终端中快速管理个人待办事项，并借此练习 Go 工程开发。

## 6. 使用方式
用户通过命令行执行程序，例如：

```bash
todo add "learn go"
todo list
todo done 1
todo delete 2
todo search go
```

## 7. 核心概念

### 7.1 Todo
一个待办事项对象，至少包含以下字段：

- id: 唯一标识
- title: 待办内容
- done: 是否完成
- created_at: 创建时间
- updated_at: 更新时间

### 7.2 Store
用于负责 Todo 数据的持久化读写。本项目第一期使用 JSON 文件实现。

### 7.3 Service
用于承载业务逻辑，例如：新增、删除、标记完成、搜索。

### 7.4 Command
命令行入口层，用于接收参数、调用 service、输出结果。

## 8. 功能需求

### 8.1 新增待办事项
**命令**
```bash
todo add "learn go"
```

**输入**
- title: 字符串，必填

**规则**
- title 不能为空
- title 去掉首尾空格后不能为空

**输出**
- 成功时提示创建成功，并显示 ID
- 失败时返回清晰错误

### 8.2 查看待办列表
**命令**
```bash
todo list
```

**输出**
- 展示所有待办事项
- 每项至少显示：id、title、done 状态

**扩展方向（本期可不做）**
- 只看未完成
- 只看已完成

### 8.3 标记完成
**命令**
```bash
todo done 1
```

**输入**
- id: 整数，必填

**规则**
- id 对应的待办必须存在
- 已完成项重复标记时应有合理提示

**输出**
- 成功时提示标记完成
- 失败时返回错误

### 8.4 删除待办
**命令**
```bash
todo delete 1
```

**输入**
- id: 整数，必填

**规则**
- id 对应的待办必须存在

**输出**
- 成功时提示删除成功
- 失败时返回错误

### 8.5 搜索待办
**命令**
```bash
todo search go
```

**输入**
- keyword: 字符串，必填

**规则**
- keyword 不能为空

**输出**
- 返回标题中包含 keyword 的待办列表
- 若无结果，给出空结果提示

## 9. 非功能需求

### 9.1 可维护性
- 命令层、业务层、存储层要分离
- 不允许在命令层直接操作文件
- 不允许在 main.go 中堆积业务逻辑

### 9.2 可测试性
- 核心业务逻辑应可单独测试
- 存储层与业务层应解耦，便于 mock 或替换

### 9.3 可扩展性
后续应能平滑扩展以下能力：
- 切换为 SQLite
- 增加 update 命令
- 增加 list filter
- 增加 config file
- 增加 structured logging

### 9.4 可观察性
- 关键错误可定位
- 错误返回要包含足够上下文

## 10. 技术约束
- 语言：Go
- 存储：本地 JSON 文件
- 运行方式：命令行
- 第一阶段不引入数据库
- 第一阶段不强制依赖重型框架

## 11. 建议目录结构
```text
todo-cli/
├── cmd/
│   ├── root.go
│   ├── add.go
│   ├── list.go
│   ├── done.go
│   ├── delete.go
│   └── search.go
├── internal/
│   ├── model/
│   │   └── todo.go
│   ├── service/
│   │   └── todo_service.go
│   ├── store/
│   │   └── file_store.go
│   └── config/
│       └── config.go
├── data/
│   └── todos.json
├── main.go
└── go.mod
```

## 12. 分层职责

### 12.1 main.go
负责程序启动，只做：
- 初始化
- 加载配置
- 执行命令

### 12.2 cmd 层
负责：
- 解析命令行参数
- 调用 service
- 打印用户可见输出

不负责：
- 文件读写
- 核心业务规则

### 12.3 service 层
负责：
- 参数业务校验
- 生成 ID
- 业务规则判断
- 调用 store 持久化

### 12.4 store 层
负责：
- 从 JSON 文件读取 todos
- 将 todos 写回 JSON 文件

### 12.5 model 层
负责：
- 定义 Todo 数据结构

## 13. 数据模型
```go
type Todo struct {
    ID        int       `json:"id"`
    Title     string    `json:"title"`
    Done      bool      `json:"done"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

## 14. 错误处理要求
- 不使用 panic 处理业务错误
- 错误要逐层 return
- 必要时使用 fmt.Errorf("xxx: %w", err) 包装错误
- 面向用户的报错应简洁清晰
- 面向开发排查的信息应保留上下文

## 15. 测试要求
第一阶段至少覆盖以下 service 用例：
- Add 成功
- Add 空标题失败
- Done 成功
- Done 不存在 ID 失败
- Delete 成功
- Search 返回匹配结果

## 16. 里程碑

### Milestone 1：最小可运行版本
- add
- list
- done
- delete
- JSON 持久化

### Milestone 2：增强版本
- search
- 更清晰的错误处理
- 基础测试

### Milestone 3：工程化整理
- 优化目录结构
- 引入 config
- 引入 logger
- 改善输出格式

## 17. 验收标准
满足以下条件即可认为第一阶段完成：

1. 可以通过命令行新增、查看、完成、删除、搜索待办
2. 数据能保存到本地文件并在重启后保留
3. 目录结构具备基本分层
4. 核心业务逻辑具备单元测试
5. 错误信息基本清晰可定位

## 18. 后续演进方向
- 增加 update 命令
- 支持 list --done / --undone
- 切换到 SQLite
- 增加导出功能
- 提供 HTTP API 版本
- 将 service / repository 模式迁移到后续 Web 项目

