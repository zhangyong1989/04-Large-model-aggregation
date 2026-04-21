# LLM Gateway Python SDK

Python SDK for the LLM Gateway multi-vendor AI model aggregation service.

## Installation

```bash
pip install llm-gateway-sdk
# or from source
pip install -e sdk/python
```

## Quick Start

```python
from llm_gateway import Client

client = Client(
    base_url="http://localhost:8080",
    api_key="sk-your-api-key"
)

# Non-streaming chat
response = client.chat("gpt-4o", [
    {"role": "user", "content": "Hello!"}
])
print(response.choices[0].message.content)

# Streaming chat
for chunk in client.chat_stream("gpt-4o", [
    {"role": "user", "content": "Tell me a story"}
]):
    print(chunk.content, end="", flush=True)

# List models
models = client.list_models()
for m in models:
    print(m.id)
```

## Async Support

```python
import asyncio
from llm_gateway import AsyncClient

async def main():
    client = AsyncClient(
        base_url="http://localhost:8080",
        api_key="sk-your-api-key"
    )
    response = await client.chat("gpt-4o", [
        {"role": "user", "content": "Hello!"}
    ])
    print(response.choices[0].message.content)
    await client.close()

asyncio.run(main())
```
