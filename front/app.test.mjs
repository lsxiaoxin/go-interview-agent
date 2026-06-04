import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  basename,
  buildApiUrl,
  formatScore,
  getFileValidationError,
  normalizeApiBase,
  parseApiError,
} from "./app.js";

describe("api url helpers", () => {
  it("normalizes empty and trailing slash api bases", () => {
    assert.equal(normalizeApiBase(""), "http://localhost:8080");
    assert.equal(normalizeApiBase(" http://localhost:8080/// "), "http://localhost:8080");
  });

  it("builds paths with a single slash", () => {
    assert.equal(buildApiUrl("http://localhost:8080/", "ask"), "http://localhost:8080/ask");
    assert.equal(buildApiUrl("http://localhost:8080", "/health"), "http://localhost:8080/health");
  });
});

describe("response formatting", () => {
  it("uses backend error messages when available", () => {
    assert.equal(parseApiError({ error: "question is required" }), "question is required");
    assert.equal(parseApiError({ message: "upload success" }), "upload success");
    assert.equal(parseApiError({}, "fallback"), "fallback");
  });

  it("formats source metadata for display", () => {
    assert.equal(basename("data/uploads/redis.md"), "redis.md");
    assert.equal(basename(""), "unknown");
    assert.equal(formatScore(3), "3");
    assert.equal(formatScore(2.345), "2.35");
    assert.equal(formatScore("bad"), "0");
  });
});

describe("file validation", () => {
  it("accepts markdown and txt files", () => {
    assert.equal(getFileValidationError({ name: "redis.md" }), "");
    assert.equal(getFileValidationError({ name: "notes.TXT" }), "");
  });

  it("rejects missing or unsupported files", () => {
    assert.equal(getFileValidationError(null), "请选择 Markdown 或 TXT 文件");
    assert.equal(getFileValidationError({ name: "notes.pdf" }), "仅支持 .md 和 .txt 文件");
    assert.equal(getFileValidationError({ name: " " }), "文件名无效");
  });
});
