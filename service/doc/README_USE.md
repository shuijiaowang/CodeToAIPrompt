## 服务端使用说明

这个服务支持两种运行方式：

1. 启动后直接按配置生成 txt，然后结束。
2. 启动 HTTP 服务，等待接口调用后再生成 txt。

### 配置文件位置

运行时主要使用两个配置文件：

- `config/config_default.json`
  - 默认配置文件。
  - 用于保存系统默认值。

- `config.json`
  - 当前运行配置文件。
  - 用于覆盖默认配置。
  - 平时主要修改这个文件。

### 配置优先级

参数覆盖顺序如下：

`默认参数 < config.json < API 传参参数`

也就是说：

- 没有传 API 参数时，使用 `config.json`。
- `config.json` 没写时，回退到 `config/config_default.json`。
- 如果接口传了参数，则接口参数优先。

过滤相关补充：

- 现在支持通过 `exclude_dirs` 排除目录。
- 现在支持通过 `exclude_files` 排除具体文件。
- 现在支持通过 `global_strip` / `vue_strip` 过滤文件中的块内容。

### 直接运行并生成 txt

将 `config.json` 中的 `enable_listen` 设为 `false`：

```json
{
  "enable_listen": false,
  "repo_root": "E:/code/CodeToAIPrompt",
  "task_prompt": "请根据项目代码和 docs 文档生成一个可直接发给 AI 的完整提示词文本。"
}
```

然后在 `service` 目录运行：

```powershell
go run .
```

程序会：

1. 读取 `config.json`
2. 扫描 `repo_root`
3. 读取 `docs` 文档
4. 生成 `ask_ai_xxx.txt`
5. 程序结束

默认输出目录通常是：

`<repo_root>/ask_ai_outputs/`

### 启动监听模式

将 `config.json` 中的 `enable_listen` 设为 `true`：

```json
{
  "enable_listen": true,
  "listen_addr": "127.0.0.1:8080"
}
```

然后运行：

```powershell
go run .
```

程序会启动 HTTP 服务并监听 `listen_addr`，不会在启动时自动生成 txt。

### 接口说明

- `GET /health`
  - 健康检查接口。

- `POST /api/prompt/generate`
  - 生成提示词文件接口。

请求体示例：

```json
{
  "repo_root": "E:/code/CodeToAIPrompt",
  "task_prompt": "请分析这个项目的结构",
  "max_file_bytes": 200000,
  "output_dir": "ask_ai_outputs",
  "include_extensions": [".go", ".md", ".txt"]
}
```

### 常用配置项

- `enable_listen`
  - 是否启用 HTTP 监听。

- `listen_addr`
  - HTTP 服务监听地址。

- `repo_root`
  - 要扫描的仓库根目录。

- `task_prompt`
  - 写入最终 Prompt 的任务描述。

- `output_dir_name`
  - 默认输出目录名。

- `max_file_bytes`
  - 单个文件允许读取的最大字节数。

- `include_extensions`
  - 允许扫描的文件扩展名列表。

- `exclude_dirs`
  - 扫描时排除的目录列表。

- `exclude_files`
  - 扫描时排除的具体文件列表。
  - 建议填写相对于 `repo_root` 的路径，例如：`["src/main.ts", "web/src/App.vue"]`。

- `global_strip`
  - 全局块过滤列表（当前主要对 `.html/.htm` 生效）。
  - 可选值：`style`、`script`

- `vue_strip`
  - Vue 单文件组件（`.vue`）的块过滤列表。
  - 可选值：`style`、`script`、`template`
  - 优先级规则：
    - `vue_strip` **优先级高于** `global_strip`
    - 如果 `vue_strip` **为空** 且 `global_strip` 非空，则 **`.vue` 不过滤**，但 **`.html` 仍会按 `global_strip` 过滤**

- `doc_files`
  - 会从 `<repo_root>/docs` 中读取的文档文件名列表。
