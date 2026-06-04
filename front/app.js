const DEFAULT_API_BASE = "http://localhost:8080";
const API_BASE_STORAGE_KEY = "goInterviewAgent.apiBase";

const state = {
  selectedFile: null,
  lastAnswer: "",
};

export function normalizeApiBase(value) {
  const trimmed = String(value || "").trim();
  if (!trimmed) {
    return DEFAULT_API_BASE;
  }
  return trimmed.replace(/\/+$/, "");
}

export function buildApiUrl(base, path) {
  const normalizedBase = normalizeApiBase(base);
  const normalizedPath = String(path || "").startsWith("/") ? path : `/${path}`;
  return `${normalizedBase}${normalizedPath}`;
}

export function basename(path) {
  const value = String(path || "").trim();
  if (!value) {
    return "unknown";
  }
  const parts = value.split(/[\\/]/).filter(Boolean);
  return parts.at(-1) || value;
}

export function formatScore(score) {
  const numericScore = Number(score);
  if (!Number.isFinite(numericScore)) {
    return "0";
  }
  return numericScore % 1 === 0 ? String(numericScore) : numericScore.toFixed(2);
}

export function getFileValidationError(file) {
  if (!file) {
    return "请选择 Markdown 或 TXT 文件";
  }
  const filename = String(file.name || "").trim();
  if (!filename) {
    return "文件名无效";
  }
  if (!/\.(md|txt)$/i.test(filename)) {
    return "仅支持 .md 和 .txt 文件";
  }
  return "";
}

export function parseApiError(payload, fallback = "请求失败") {
  if (!payload) {
    return fallback;
  }
  if (typeof payload === "string") {
    return payload || fallback;
  }
  if (typeof payload.error === "string" && payload.error.trim()) {
    return payload.error.trim();
  }
  if (typeof payload.message === "string" && payload.message.trim()) {
    return payload.message.trim();
  }
  return fallback;
}

async function readResponseBody(response) {
  const contentType = response.headers.get("content-type") || "";
  if (contentType.includes("application/json")) {
    return response.json();
  }
  return response.text();
}

async function requestJson(apiBase, path, options = {}) {
  const response = await fetch(buildApiUrl(apiBase, path), options);
  const payload = await readResponseBody(response);
  if (!response.ok) {
    throw new Error(parseApiError(payload, `${response.status} ${response.statusText}`));
  }
  return payload;
}

function getElements() {
  return {
    apiBaseInput: document.querySelector("#apiBaseInput"),
    healthDot: document.querySelector("#healthDot"),
    healthText: document.querySelector("#healthText"),
    checkHealthButton: document.querySelector("#checkHealthButton"),
    uploadDropzone: document.querySelector("#uploadDropzone"),
    fileInput: document.querySelector("#fileInput"),
    fileNameText: document.querySelector("#fileNameText"),
    fileMetaText: document.querySelector("#fileMetaText"),
    uploadButton: document.querySelector("#uploadButton"),
    uploadResult: document.querySelector("#uploadResult"),
    lastChunks: document.querySelector("#lastChunks"),
    lastSources: document.querySelector("#lastSources"),
    questionInput: document.querySelector("#questionInput"),
    askButton: document.querySelector("#askButton"),
    askButtonText: document.querySelector("#askButtonText"),
    clearButton: document.querySelector("#clearButton"),
    copyButton: document.querySelector("#copyButton"),
    answerMeta: document.querySelector("#answerMeta"),
    answerEmpty: document.querySelector("#answerEmpty"),
    answerContent: document.querySelector("#answerContent"),
    sourcesPanel: document.querySelector("#sourcesPanel"),
    sourcesList: document.querySelector("#sourcesList"),
    toast: document.querySelector("#toast"),
    quickButtons: [...document.querySelectorAll("[data-question]")],
  };
}

function getApiBase(elements) {
  const apiBase = normalizeApiBase(elements.apiBaseInput.value);
  elements.apiBaseInput.value = apiBase;
  localStorage.setItem(API_BASE_STORAGE_KEY, apiBase);
  return apiBase;
}

function setHealth(elements, status, message) {
  elements.healthDot.className = `status-dot status-dot--${status}`;
  elements.healthText.textContent = message;
}

function showToast(elements, message) {
  elements.toast.textContent = message;
  elements.toast.classList.remove("hidden");
  window.clearTimeout(showToast.timer);
  showToast.timer = window.setTimeout(() => {
    elements.toast.classList.add("hidden");
  }, 2600);
}

async function checkHealth(elements) {
  const apiBase = getApiBase(elements);
  elements.checkHealthButton.disabled = true;
  setHealth(elements, "idle", "连接中");
  try {
    const payload = await requestJson(apiBase, "/health");
    if (payload?.status === "ok") {
      setHealth(elements, "ok", "已连接");
      return true;
    }
    setHealth(elements, "bad", "响应异常");
    return false;
  } catch (error) {
    setHealth(elements, "bad", error.message || "连接失败");
    return false;
  } finally {
    elements.checkHealthButton.disabled = false;
  }
}

function selectFile(elements, file) {
  state.selectedFile = file || null;
  const error = getFileValidationError(file);
  elements.uploadButton.disabled = Boolean(error);
  elements.fileNameText.textContent = file?.name || "选择 Markdown/TXT";
  const fileSize = Number(file?.size || 0);
  elements.fileMetaText.textContent = error || `${Math.max(1, Math.ceil(fileSize / 1024))} KB`;
  elements.fileMetaText.classList.toggle("is-error", Boolean(error));
  elements.uploadResult.textContent = "";
  elements.uploadResult.className = "result-line";
}

async function uploadSelectedFile(elements) {
  const error = getFileValidationError(state.selectedFile);
  if (error) {
    showToast(elements, error);
    return;
  }

  const apiBase = getApiBase(elements);
  const form = new FormData();
  form.append("file", state.selectedFile);

  elements.uploadButton.disabled = true;
  elements.uploadButton.textContent = "上传中...";
  try {
    const payload = await requestJson(apiBase, "/upload", {
      method: "POST",
      body: form,
    });
    elements.uploadResult.textContent = `${payload.filename} 已索引 ${payload.chunks} 个 chunks`;
    elements.uploadResult.className = "result-line is-success";
    elements.lastChunks.textContent = String(payload.chunks || 0);
    showToast(elements, "知识库已更新");
  } catch (error) {
    elements.uploadResult.textContent = error.message || "上传失败";
    elements.uploadResult.className = "result-line is-error";
    showToast(elements, elements.uploadResult.textContent);
  } finally {
    elements.uploadButton.textContent = "上传并索引";
    elements.uploadButton.disabled = Boolean(getFileValidationError(state.selectedFile));
  }
}

function renderSources(elements, sources) {
  elements.sourcesList.innerHTML = "";
  elements.lastSources.textContent = String(sources.length);

  if (!sources.length) {
    elements.sourcesPanel.classList.add("hidden");
    return;
  }

  const fragment = document.createDocumentFragment();
  for (const source of sources) {
    const row = document.createElement("div");
    row.className = "source-row";

    const head = document.createElement("div");
    head.className = "source-head";

    const name = document.createElement("span");
    name.className = "source-name";
    name.textContent = basename(source.source || source.id);

    const score = document.createElement("span");
    score.className = "source-score";
    score.textContent = `匹配 ${formatScore(source.score)}`;

    const preview = document.createElement("p");
    preview.className = "source-preview";
    preview.textContent = source.preview || "无预览";

    head.append(name, score);
    row.append(head, preview);
    fragment.append(row);
  }

  elements.sourcesList.append(fragment);
  elements.sourcesPanel.classList.remove("hidden");
}

function renderAnswer(elements, payload, elapsedMs) {
  const answer = String(payload.answer || "").trim();
  const sources = Array.isArray(payload.sources) ? payload.sources : [];
  state.lastAnswer = answer;

  elements.answerEmpty.classList.add("hidden");
  elements.answerContent.classList.remove("hidden");
  elements.answerContent.textContent = answer || "后端返回了空回答";
  elements.answerMeta.textContent = `${sources.length} 个来源 · ${(elapsedMs / 1000).toFixed(1)}s`;
  elements.copyButton.disabled = !answer;
  renderSources(elements, sources);
}

async function askQuestion(elements) {
  const question = elements.questionInput.value.trim();
  if (!question) {
    showToast(elements, "请输入问题");
    elements.questionInput.focus();
    return;
  }

  const apiBase = getApiBase(elements);
  elements.askButton.disabled = true;
  elements.askButtonText.textContent = "生成中...";
  elements.answerMeta.textContent = "检索中";
  elements.answerEmpty.classList.add("hidden");
  elements.answerContent.classList.remove("hidden");
  elements.answerContent.classList.remove("is-error");
  elements.answerContent.textContent = "正在生成回答...";
  elements.sourcesPanel.classList.add("hidden");

  const startedAt = performance.now();
  try {
    const payload = await requestJson(apiBase, "/ask", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ question }),
    });
    renderAnswer(elements, payload, performance.now() - startedAt);
  } catch (error) {
    state.lastAnswer = "";
    elements.copyButton.disabled = true;
    elements.answerMeta.textContent = "请求失败";
    elements.answerContent.textContent = error.message || "生成失败";
    elements.answerContent.classList.add("is-error");
    showToast(elements, elements.answerContent.textContent);
  } finally {
    elements.askButton.disabled = false;
    elements.askButtonText.textContent = "生成回答";
  }
}

async function copyAnswer(elements) {
  if (!state.lastAnswer) {
    return;
  }
  try {
    await navigator.clipboard.writeText(state.lastAnswer);
    showToast(elements, "回答已复制");
  } catch {
    showToast(elements, "复制失败");
  }
}

function resetAnswer(elements) {
  state.lastAnswer = "";
  elements.questionInput.value = "";
  elements.answerMeta.textContent = "等待提问";
  elements.answerContent.textContent = "";
  elements.answerContent.classList.add("hidden");
  elements.sourcesPanel.classList.add("hidden");
  elements.answerEmpty.classList.remove("hidden");
  elements.copyButton.disabled = true;
  elements.lastSources.textContent = "0";
}

function bindEvents(elements) {
  elements.checkHealthButton.addEventListener("click", () => checkHealth(elements));
  elements.apiBaseInput.addEventListener("change", () => checkHealth(elements));

  elements.fileInput.addEventListener("change", () => {
    selectFile(elements, elements.fileInput.files?.[0]);
  });

  for (const eventName of ["dragenter", "dragover"]) {
    elements.uploadDropzone.addEventListener(eventName, (event) => {
      event.preventDefault();
      elements.uploadDropzone.classList.add("is-dragging");
    });
  }

  for (const eventName of ["dragleave", "drop"]) {
    elements.uploadDropzone.addEventListener(eventName, (event) => {
      event.preventDefault();
      elements.uploadDropzone.classList.remove("is-dragging");
    });
  }

  elements.uploadDropzone.addEventListener("drop", (event) => {
    const file = event.dataTransfer?.files?.[0];
    if (file) {
      selectFile(elements, file);
    }
  });

  elements.uploadButton.addEventListener("click", () => uploadSelectedFile(elements));
  elements.askButton.addEventListener("click", () => askQuestion(elements));
  elements.clearButton.addEventListener("click", () => resetAnswer(elements));
  elements.copyButton.addEventListener("click", () => copyAnswer(elements));

  elements.questionInput.addEventListener("keydown", (event) => {
    if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
      event.preventDefault();
      askQuestion(elements);
    }
  });

  for (const button of elements.quickButtons) {
    button.addEventListener("click", () => {
      elements.questionInput.value = button.dataset.question || "";
      elements.questionInput.focus();
    });
  }
}

function initApp() {
  const elements = getElements();
  elements.apiBaseInput.value = normalizeApiBase(
    localStorage.getItem(API_BASE_STORAGE_KEY) || DEFAULT_API_BASE,
  );
  bindEvents(elements);
  checkHealth(elements);
}

if (typeof document !== "undefined") {
  initApp();
}
