## 服务端开发说明

本目录下各个 Go 文件的职责如下。

### 入口与配置

- `main.go`
  - 程序启动入口。
  - 根据 `config.json` 中的 `enable_listen` 决定运行模式：
    - `true`：启动 HTTP 服务，等待接口请求。
    - `false`：启动后立即按配置生成一次 txt 文件，然后结束程序。

- `config/config.go`（包 `config`）
  - 定义服务运行所需的配置结构体 `Config`。
  - 提供 `Load` 函数，按顺序读取默认配置和运行配置，并完成覆盖。

- `config/config_default.json`
  - 保存系统默认配置。
  - 如果要调整默认参数，直接修改这个文件即可，不需要改 Go 代码。

- `config.json`
  - 运行时配置文件。
  - 放在 `main.go` 所在目录打包后的可执行文件同级。
  - 每次运行程序时都会读取该文件，并覆盖 `config/config_default.json` 中的默认值。
  - `enable_listen` 用于控制是“监听接口”还是“启动即执行一次并退出”。

### 控制器层

- `controller/routes.go`（包 `controller`）
  - 定义 `RegisterRoutes` 函数，负责注册 HTTP 路由。
  - 包含健康检查接口 `/health`。
  - 包含生成 AI 提示文件的接口 `/api/prompt/generate`。

- `controller/prompt.go`（包 `controller`）
  - 定义 HTTP 层使用的 `GeneratePromptRequest` / `GeneratePromptResponse` 结构。
  - 在 `GeneratePrompt` 中对接 service 层，将 Web 请求转换为内部服务调用。

### 业务层

- `services/prompt_service.go`（包 `services`）
  - 定义核心业务请求/响应结构 `GeneratePromptRequest` / `GeneratePromptResponse`。
  - 实现 `GeneratePrompt` 函数：
    - 读取仓库根目录与任务描述。
    - 读取 `docs` 下的约束文档。
    - 扫描代码文件。
    - 组合生成可直接粘贴给 AI 的 `ask_ai_xxx.txt` 文本。
  - 内部包含 `buildOverviewText`、`buildPromptText`、`sanitizePrompt`、`langHintFromExt` 等辅助函数。

### 工具层

- `util/scanner.go`（包 `util`）
  - 定义文件扫描结果结构体 `ScannedFile`。
  - 实现 `ScanFiles`，按扩展名、排除目录、单文件最大长度等条件扫描仓库文件。
  - 提供 `normalizeExts`、`extAllowed`、`readTextWithLimit` 等辅助函数。

- `util/docs_reader.go`（包 `util`）
  - 实现 `ReadDocsConstraints`。
  - 从 `<repo_root>/docs` 目录读取配置中指定的文档。
  - 将文档内容拼接成 Prompt 中的「使用约束」部分，并返回缺失的文档列表。

### 分层建议

后续如果要扩展功能，建议继续保持当前分层结构：

- 配置层：`config`
- 控制器层：`controller`
- 服务层：`services`
- 工具层：`util`
