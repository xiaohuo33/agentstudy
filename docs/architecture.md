# AI 后端学习项目架构

## 当前目标

先做一个基础但干净的 AI 后端骨架，能支持：

- 普通 Chat API
- SSE 流式 Chat API
- Provider 抽象
- 请求校验和错误返回
- 后续扩展 Prompt、结构化输出、Tool Calling、RAG、Agent

## 分层

```text
HTTP 层
  -> Chat Service
    -> AI Provider
```

### HTTP 层

负责路由、JSON 解析、SSE 输出和 HTTP 错误码。

### Chat Service

负责聊天业务规则，例如消息清洗、参数校验、上下文组织。后面会继续加入 Prompt 渲染、模型重试和日志记录。

### AI Provider

负责屏蔽不同模型供应商的差异。当前只有 `mock`，后面可以加入：

- OpenAI-compatible Provider
- Ollama Provider
- Doubao / Qwen / DeepSeek Provider

## 下一步学习顺序

1. 把 `mock` Provider 替换成真实模型 API。
2. 给 `/v1/chat/stream` 加更完整的 SSE 错误处理和客户端断开处理。
3. 增加 Prompt 模板和版本管理。
4. 增加结构化输出接口。
5. 增加 Tool Calling 示例。
6. 增加 Embedding 和本地向量检索，开始做 RAG。
