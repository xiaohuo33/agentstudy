# 01 术语表

## LLM

Large Language Model，大语言模型。后端开发里可以把它理解成一个擅长理解和生成文本的外部服务。

## Message

一次模型请求里的消息。常见角色有：

- `system`：全局规则和角色设定。
- `user`：用户输入。
- `assistant`：模型历史回复。

## Prompt

给模型的指令和上下文。Prompt 不只是用户输入，也包括 system message、历史消息、检索出来的资料和格式要求。

## Token

模型处理文本的基本单位。Token 数量影响成本、速度和上下文窗口占用。

## Context Window

上下文窗口。模型一次请求能看到的最大 token 范围，包括输入消息和即将生成的输出。

## Temperature

控制输出随机性的参数。值越低越稳定，值越高越发散。

## Hallucination

幻觉。模型生成了看起来合理、但实际不可靠或不存在的信息。

## Structured Output

结构化输出。让模型按 JSON、枚举、Schema 等格式返回，方便后端解析和校验。

## Tool Calling

工具调用。模型根据用户意图选择调用后端函数或业务接口，例如查订单、查库存、创建工单。

## RAG

Retrieval-Augmented Generation，检索增强生成。先从知识库或数据库检索相关内容，再把内容交给模型生成答案。

## Provider

模型供应商适配层。当前项目里的 `ai.Provider` 用来屏蔽 mock、OpenAI、Ollama 等不同模型来源的差异。

## SSE

Server-Sent Events。服务端向客户端持续推送文本事件，适合做模型流式输出。
