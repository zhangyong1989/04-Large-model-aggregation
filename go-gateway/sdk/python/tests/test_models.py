"""Tests for LLM Gateway Python SDK"""

from llm_gateway.models import ChatResponse, StreamChunk, Message, Model, Usage


def test_chat_response_from_dict():
    data = {
        "id": "chatcmpl-123",
        "object": "chat.completion",
        "model": "gpt-4o",
        "choices": [
            {
                "index": 0,
                "message": {"role": "assistant", "content": "Hello!"},
                "finish_reason": "stop",
            }
        ],
        "usage": {
            "prompt_tokens": 10,
            "completion_tokens": 5,
            "total_tokens": 15,
        },
        "created": 1700000000,
    }
    resp = ChatResponse.from_dict(data)
    assert resp.id == "chatcmpl-123"
    assert resp.model == "gpt-4o"
    assert len(resp.choices) == 1
    assert resp.choices[0].message.content == "Hello!"
    assert resp.choices[0].finish_reason == "stop"
    assert resp.usage.total_tokens == 15


def test_stream_chunk_from_sse():
    data = {
        "choices": [
            {
                "delta": {"content": "Hello"},
                "finish_reason": None,
            }
        ],
        "model": "gpt-4o",
    }
    chunk = StreamChunk.from_sse_data(data)
    assert chunk is not None
    assert chunk.content == "Hello"
    assert chunk.finish_reason is None
    assert chunk.model == "gpt-4o"


def test_stream_chunk_with_usage():
    data = {
        "choices": [{"delta": {}, "finish_reason": "stop"}],
        "model": "gpt-4o",
        "usage": {"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15},
    }
    chunk = StreamChunk.from_sse_data(data)
    assert chunk is not None
    assert chunk.finish_reason == "stop"
    assert chunk.usage is not None
    assert chunk.usage.total_tokens == 15


def test_stream_chunk_empty_choices():
    data = {"choices": []}
    chunk = StreamChunk.from_sse_data(data)
    assert chunk is None


def test_model_from_dict():
    data = {"id": "gpt-4o", "object": "model", "owned_by": "openai"}
    m = Model.from_dict(data)
    assert m.id == "gpt-4o"
    assert m.owned_by == "openai"


def test_message_from_dict():
    msg = Message.from_dict({"role": "user", "content": "Hi"})
    assert msg.role == "user"
    assert msg.content == "Hi"
