"""LLM Gateway Client - Sync & Async"""

import json
from typing import Any, Dict, Generator, List, Optional

import httpx

from .models import ChatResponse, Model, StreamChunk


class Client:
    """Synchronous LLM Gateway client"""

    def __init__(
        self,
        base_url: str = "http://localhost:8080",
        api_key: str = "",
        timeout: float = 120.0,
        **kwargs: Any,
    ):
        self.base_url = base_url.rstrip("/")
        self._client = httpx.Client(
            base_url=self.base_url,
            headers={
                "Authorization": f"Bearer {api_key}",
                "Content-Type": "application/json",
            },
            timeout=timeout,
            **kwargs,
        )

    def chat(
        self,
        model: str,
        messages: List[Dict[str, str]],
        max_tokens: Optional[int] = None,
        temperature: Optional[float] = None,
        **kwargs: Any,
    ) -> ChatResponse:
        """Send a non-streaming chat completion request."""
        body: Dict[str, Any] = {
            "model": model,
            "messages": messages,
            "stream": False,
        }
        if max_tokens is not None:
            body["max_tokens"] = max_tokens
        if temperature is not None:
            body["temperature"] = temperature
        body.update(kwargs)

        resp = self._client.post("/v1/chat/completions", json=body)
        resp.raise_for_status()
        return ChatResponse.from_dict(resp.json())

    def chat_stream(
        self,
        model: str,
        messages: List[Dict[str, str]],
        max_tokens: Optional[int] = None,
        temperature: Optional[float] = None,
        **kwargs: Any,
    ) -> Generator[StreamChunk, None, None]:
        """Send a streaming chat completion request. Yields StreamChunk objects."""
        body: Dict[str, Any] = {
            "model": model,
            "messages": messages,
            "stream": True,
        }
        if max_tokens is not None:
            body["max_tokens"] = max_tokens
        if temperature is not None:
            body["temperature"] = temperature
        body.update(kwargs)

        with self._client.stream("POST", "/v1/chat/completions", json=body) as resp:
            resp.raise_for_status()
            for line in resp.iter_lines():
                if not line or not line.startswith("data: "):
                    continue
                data_str = line[6:]
                if data_str.strip() == "[DONE]":
                    break
                try:
                    data = json.loads(data_str)
                    chunk = StreamChunk.from_sse_data(data)
                    if chunk:
                        yield chunk
                except json.JSONDecodeError:
                    continue

    def list_models(self) -> List[Model]:
        """List available models."""
        resp = self._client.get("/v1/models")
        resp.raise_for_status()
        data = resp.json().get("data", [])
        return [Model.from_dict(m) for m in data]

    def close(self) -> None:
        """Close the HTTP client."""
        self._client.close()

    def __enter__(self) -> "Client":
        return self

    def __exit__(self, *args: Any) -> None:
        self.close()


class AsyncClient:
    """Asynchronous LLM Gateway client"""

    def __init__(
        self,
        base_url: str = "http://localhost:8080",
        api_key: str = "",
        timeout: float = 120.0,
        **kwargs: Any,
    ):
        self.base_url = base_url.rstrip("/")
        self._client = httpx.AsyncClient(
            base_url=self.base_url,
            headers={
                "Authorization": f"Bearer {api_key}",
                "Content-Type": "application/json",
            },
            timeout=timeout,
            **kwargs,
        )

    async def chat(
        self,
        model: str,
        messages: List[Dict[str, str]],
        max_tokens: Optional[int] = None,
        temperature: Optional[float] = None,
        **kwargs: Any,
    ) -> ChatResponse:
        """Send a non-streaming chat completion request."""
        body: Dict[str, Any] = {
            "model": model,
            "messages": messages,
            "stream": False,
        }
        if max_tokens is not None:
            body["max_tokens"] = max_tokens
        if temperature is not None:
            body["temperature"] = temperature
        body.update(kwargs)

        resp = await self._client.post("/v1/chat/completions", json=body)
        resp.raise_for_status()
        return ChatResponse.from_dict(resp.json())

    async def chat_stream(
        self,
        model: str,
        messages: List[Dict[str, str]],
        max_tokens: Optional[int] = None,
        temperature: Optional[float] = None,
        **kwargs: Any,
    ):
        """Send a streaming chat completion request. Async yields StreamChunk."""
        body: Dict[str, Any] = {
            "model": model,
            "messages": messages,
            "stream": True,
        }
        if max_tokens is not None:
            body["max_tokens"] = max_tokens
        if temperature is not None:
            body["temperature"] = temperature
        body.update(kwargs)

        async with self._client.stream("POST", "/v1/chat/completions", json=body) as resp:
            resp.raise_for_status()
            async for line in resp.aiter_lines():
                if not line or not line.startswith("data: "):
                    continue
                data_str = line[6:]
                if data_str.strip() == "[DONE]":
                    break
                try:
                    data = json.loads(data_str)
                    chunk = StreamChunk.from_sse_data(data)
                    if chunk:
                        yield chunk
                except json.JSONDecodeError:
                    continue

    async def list_models(self) -> List[Model]:
        """List available models."""
        resp = await self._client.get("/v1/models")
        resp.raise_for_status()
        data = resp.json().get("data", [])
        return [Model.from_dict(m) for m in data]

    async def close(self) -> None:
        """Close the HTTP client."""
        await self._client.aclose()

    async def __aenter__(self) -> "AsyncClient":
        return self

    async def __aexit__(self, *args: Any) -> None:
        await self.close()
