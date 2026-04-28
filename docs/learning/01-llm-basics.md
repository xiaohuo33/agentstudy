# 01 LLM 基础

## 怎么开始

先按 [01-start-here.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-start-here.md) 的顺序学，再做 [01-exercises.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-exercises.md) 里的练习。遇到概念卡住时查 [01-glossary.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-glossary.md)。

## 学习目标

这一部分先理解大模型作为后端依赖时的基本特性。目标不是训练模型，而是知道怎样把模型安全、稳定地接入后端系统。

学完后应该能回答：

- LLM 和普通后端函数有什么不同？
- Token、上下文窗口、temperature 分别影响什么？
- 为什么模型会幻觉？
- 为什么后端不能完全信任模型输出？
- 为什么后续需要 RAG 和 Tool Calling？

## 核心概念

### LLM

LLM 是根据上下文预测后续文本的模型。它很擅长理解、生成、归纳、改写和推理，但输出不是确定性的。

后端视角下，LLM 更像一个外部智能服务，而不是普通函数：

- 普通函数：相同输入通常得到相同输出。
- LLM：相同输入也可能得到不同输出。
- 普通函数：错误通常可枚举。
- LLM：错误可能表现为胡编、漏字段、答非所问或格式漂移。

### Token

Token 是模型处理文本的基本单位，可以粗略理解成“文本切片”。中文、英文、标点都会被切成 token。

Token 会影响：

- 请求成本
- 响应成本
- 上下文窗口占用
- 生成速度

项目里的 `mock` Provider 目前只做了粗略 token 估算，真实模型会返回更准确的 usage。

### 上下文窗口

上下文窗口是模型一次请求能看到的最大内容，包括 system、user、assistant 消息，以及模型准备生成的回复。

后端要关注：

- 多轮对话会不断占用上下文。
- 文档问答不能无限塞全文。
- 超出窗口后，需要摘要、截断或检索。

这也是后面要学习 RAG 的原因。

### temperature

`temperature` 控制输出随机性：

- 值低：更稳定，更适合分类、抽取、结构化输出。
- 值高：更发散，更适合创意写作、头脑风暴。

业务后端通常优先选择较低 temperature，因为稳定性比花哨更重要。

### 模型幻觉

幻觉是指模型生成了看起来合理、但实际不可靠的内容。

常见原因：

- 模型没有实时数据。
- 上下文里没有足够信息。
- Prompt 要求模型必须回答。
- 模型把相似知识混在一起。

后端应对方式：

- 不让模型直接决定高风险动作。
- 对模型输出做结构化校验。
- 对关键数据走数据库、搜索、业务接口或工具调用。
- 记录请求、响应和错误，方便排查。

## 和当前项目的关系

当前项目已经有三个基础入口：

```text
GET  /healthz
POST /v1/chat
POST /v1/chat/stream
```

第一部分暂时不接真实模型，只用 `mock` Provider 理解调用链：

```text
HTTP 请求
  -> Chat Service 清洗消息
    -> AI Provider 生成回复
      -> HTTP JSON / SSE 返回
```

先把这个链路看懂，后面接真实模型 API 时才不会被 SDK、鉴权、流式协议和错误处理一起淹没。

## 本阶段练习

1. 启动项目：

```bash
go run ./cmd/server
```

2. 健康检查：

```bash
curl http://localhost:8080/healthz
```

3. 普通聊天：

```bash
curl -X POST http://localhost:8080/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"LLM 和普通函数有什么不同？"}]}'
```

4. 流式聊天：

```bash
curl -N -X POST http://localhost:8080/v1/chat/stream \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"解释一下 token 是什么"}]}'
```

## 小结

第一部分只记住一个核心点：LLM 输出有价值，但不天然可信。

所以 AI 后端工程的重点不是“把模型接上就完事”，而是围绕模型输出建立：

- 校验
- 兜底
- 权限
- 日志
- 评估
- 人工确认

这些工程能力会在后面的分支里逐步加进来。
