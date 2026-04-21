"""Data models for LLM Gateway SDK"""

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional


@dataclass
class Usage:
    prompt_tokens: int = 0
    completion_tokens: int = 0
    total_tokens: int = 0


@dataclass
class Message:
    role: str = ""
    content: str = ""

    @classmethod
    def from_dict(cls, data: dict) -> "Message":
        return cls(role=data.get("role", ""), content=data.get("content", ""))


@dataclass
class ChatChoice:
    index: int = 0
    message: Message = field(default_factory=Message)
    finish_reason: str = ""

    @classmethod
    def from_dict(cls, data: dict) -> "ChatChoice":
        msg = data.get("message", {})
        return cls(
            index=data.get("index", 0),
            message=Message.from_dict(msg),
            finish_reason=data.get("finish_reason", ""),
        )


@dataclass
class ChatResponse:
    id: str = ""
    object: str = ""
    model: str = ""
    choices: List[ChatChoice] = field(default_factory=list)
    usage: Usage = field(default_factory=Usage)
    created: int = 0

    @classmethod
    def from_dict(cls, data: dict) -> "ChatResponse":
        usage_data = data.get("usage", {})
        choices = [ChatChoice.from_dict(c) for c in data.get("choices", [])]
        return cls(
            id=data.get("id", ""),
            object=data.get("object", ""),
            model=data.get("model", ""),
            choices=choices,
            usage=Usage(
                prompt_tokens=usage_data.get("prompt_tokens", 0),
                completion_tokens=usage_data.get("completion_tokens", 0),
                total_tokens=usage_data.get("total_tokens", 0),
            ),
            created=data.get("created", 0),
        )


@dataclass
class StreamChunk:
    """Represents a single SSE chunk from streaming response"""
    content: str = ""
    finish_reason: Optional[str] = None
    model: str = ""
    usage: Optional[Usage] = None

    @classmethod
    def from_sse_data(cls, data: dict) -> Optional["StreamChunk"]:
        choices = data.get("choices", [])
        if not choices:
            return None
        delta = choices[0].get("delta", {})
        usage_data = data.get("usage")
        usage = None
        if usage_data:
            usage = Usage(
                prompt_tokens=usage_data.get("prompt_tokens", 0),
                completion_tokens=usage_data.get("completion_tokens", 0),
                total_tokens=usage_data.get("total_tokens", 0),
            )
        return cls(
            content=delta.get("content", ""),
            finish_reason=choices[0].get("finish_reason"),
            model=data.get("model", ""),
            usage=usage,
        )


@dataclass
class Model:
    id: str = ""
    object: str = ""
    owned_by: str = ""

    @classmethod
    def from_dict(cls, data: dict) -> "Model":
        return cls(
            id=data.get("id", ""),
            object=data.get("object", "model"),
            owned_by=data.get("owned_by", ""),
        )
