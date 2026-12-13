import {
  CharSetVersion,
  normalizePersonalSalt,
  resolveCryptoMode,
} from '../shared/crypto-core';
import { encryptPassword, generateRandomPassword } from './crypto';

const HISTORY_STORAGE_KEY = 'epassword-history';
const SALT_STORAGE_KEY = 'epassword-personal-salt';
const MAX_HISTORY_ITEMS = 6;

let activePersonalSalt = '';
let currentVersion: CharSetVersion = 'old';
let computeSeq = 0;
let inputDebounceTimer: number | undefined;
let historyTimer: number | undefined;
let toastTimer: number | undefined;
let copyResetTimer: number | undefined;

function getElement<T extends Element>(id: string): T {
  const el = document.getElementById(id);
  if (!el) {
    throw new Error(`Missing required DOM element: #${id}`);
  }
  return el as unknown as T;
}

function loadSavedPersonalSalt(): string {
  try {
    return normalizePersonalSalt(localStorage.getItem(SALT_STORAGE_KEY));
  } catch (error) {
    console.error('Error reading personal salt:', error);
    return '';
  }
}

function persistPersonalSalt(salt: string): void {
  try {
    if (salt.length > 0) {
      localStorage.setItem(SALT_STORAGE_KEY, salt);
    } else {
      localStorage.removeItem(SALT_STORAGE_KEY);
    }
  } catch (error) {
    console.error('Error saving personal salt:', error);
  }
}

function getHistory(): string[] {
  try {
    const raw = localStorage.getItem(HISTORY_STORAGE_KEY);
    if (!raw) return [];
    const parsed: unknown = JSON.parse(raw);
    return Array.isArray(parsed)
      ? parsed.filter((item): item is string => typeof item === 'string')
      : [];
  } catch (error) {
    console.error('Error reading history:', error);
    return [];
  }
}

function saveHistory(history: string[]): void {
  try {
    if (history.length === 0) {
      localStorage.removeItem(HISTORY_STORAGE_KEY);
    } else {
      localStorage.setItem(HISTORY_STORAGE_KEY, JSON.stringify(history));
    }
  } catch (error) {
    console.error('Error saving history:', error);
  }
}

function addToHistory(input: string): void {
  const trimmed = input.trim();
  if (!trimmed) return;

  const history = getHistory().filter((item) => item !== trimmed);
  history.unshift(trimmed);
  if (history.length > MAX_HISTORY_ITEMS) {
    history.length = MAX_HISTORY_ITEMS;
  }

  saveHistory(history);
  updateHistoryDisplay();
}

function clearHistory(): void {
  saveHistory([]);
  updateHistoryDisplay();
  showToast('已清空最近使用记录');
}

function updateHistoryDisplay(): void {
  const history = getHistory();
  const historySection = getElement<HTMLElement>('history-section');
  const historyList = getElement<HTMLDivElement>('history-list');

  if (history.length === 0) {
    historySection.style.display = 'none';
    return;
  }

  historySection.style.display = 'flex';
  historyList.innerHTML = '';

  history.forEach((item) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'history-item';
    btn.textContent = item;
    btn.title = item;
    btn.addEventListener('click', () => {
      void selectFromHistory(item);
    });
    historyList.appendChild(btn);
  });
}

function updateSaltBadge(): void {
  const pill = getElement<HTMLButtonElement>('saltToggleBtn');
  const text = getElement<HTMLSpanElement>('saltToggleText');
  const mode = resolveCryptoMode(activePersonalSalt);

  if (mode === 'v2') {
    pill.classList.add('active');
    text.textContent = 'v2 · 已启用暗盐';
  } else {
    pill.classList.remove('active');
    text.textContent = 'v1 · 未设暗盐';
  }
}

function updateCharsetLabel(): void {
  const btn = getElement<HTMLButtonElement>('charsetToggleBtn');
  btn.textContent =
    currentVersion === 'new' ? '字符集：仅下划线 _' : '字符集：标准符号';
}

async function recomputeOutput(rawInput?: string): Promise<void> {
  const inputEl = getElement<HTMLInputElement>('inputPassword');
  const outputEl = getElement<HTMLInputElement>('passwordText');
  const input = (rawInput ?? inputEl.value).trim();

  const currentSeq = ++computeSeq;

  if (!input) {
    outputEl.value = '';
    outputEl.placeholder = '输入后自动生成';
    return;
  }

  if (resolveCryptoMode(activePersonalSalt) === 'v2') {
    outputEl.placeholder = '计算中...';
  }

  try {
    const result = await encryptPassword(input, {
      version: currentVersion,
      personalSalt: activePersonalSalt,
    });

    if (currentSeq !== computeSeq) {
      return;
    }

    outputEl.value = result.password;
    outputEl.placeholder = '输入后自动生成';
  } catch (error) {
    if (currentSeq === computeSeq) {
      outputEl.placeholder = '输入后自动生成';
    }
    console.error('Encryption error:', error);
  }
}

async function selectFromHistory(input: string): Promise<void> {
  const inputEl = getElement<HTMLInputElement>('inputPassword');
  inputEl.value = input;
  await recomputeOutput(input);
}

async function generateRandomInput(showFeedback = true): Promise<void> {
  const inputEl = getElement<HTMLInputElement>('inputPassword');
  const random = generateRandomPassword(12, currentVersion);
  inputEl.value = random;
  await recomputeOutput(random);
  if (showFeedback) {
    showToast('已生成随机密码');
  }
}

function showToast(message: string): void {
  const toast = getElement<HTMLDivElement>('toast');
  toast.textContent = message;
  toast.classList.add('show');
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    toast.classList.remove('show');
  }, 2400);
}

function showCopySuccess(): void {
  const copyBtn = getElement<HTMLButtonElement>('copyIcon');
  const copyText = getElement<HTMLSpanElement>('copyBtnText');
  copyBtn.classList.add('copied');
  copyText.textContent = '已复制';

  window.clearTimeout(copyResetTimer);
  copyResetTimer = window.setTimeout(() => {
    copyBtn.classList.remove('copied');
    copyText.textContent = '复制';
  }, 1500);
}

function copyTextFallback(text: string): boolean {
  try {
    window.focus();
    const textArea = document.createElement('textarea');
    textArea.value = text;
    textArea.style.position = 'fixed';
    textArea.style.left = '-999999px';
    textArea.style.top = '-999999px';
    textArea.style.opacity = '0';
    textArea.style.pointerEvents = 'none';

    document.body.appendChild(textArea);
    textArea.focus();
    textArea.select();

    let result = false;
    try {
      result = document.execCommand('copy');
    } catch (err) {
      console.error('execCommand failed:', err);
    }

    document.body.removeChild(textArea);
    return result;
  } catch (error) {
    console.error('Fallback copy failed:', error);
    return false;
  }
}

function selectText(text: string): boolean {
  try {
    const passwordField = getElement<HTMLInputElement>('passwordText');
    passwordField.readOnly = false;
    passwordField.focus();
    passwordField.select();
    passwordField.setSelectionRange?.(0, text.length);
    passwordField.readOnly = true;
    return true;
  } catch (error) {
    console.error('Text selection failed:', error);
    return false;
  }
}

async function handleCopy(): Promise<void> {
  const text = getElement<HTMLInputElement>('passwordText').value;
  if (!text) {
    showToast('暂无可复制内容');
    return;
  }

  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      showCopySuccess();
      showToast('已复制到剪贴板');
      return;
    }

    if (copyTextFallback(text)) {
      showCopySuccess();
      showToast('已复制到剪贴板');
      return;
    }

    selectText(text);
    showToast('已选中文本，请按 Ctrl+C 复制');
  } catch (error) {
    console.error('Copy error:', error);
    if (copyTextFallback(text)) {
      showCopySuccess();
      showToast('已复制到剪贴板');
    } else if (selectText(text)) {
      showToast('已选中文本，请按 Ctrl+C 复制');
    } else {
      showToast('复制失败，请手动选择');
    }
  }
}

function clearFields(): void {
  window.clearTimeout(inputDebounceTimer);
  window.clearTimeout(historyTimer);
  computeSeq++;
  const inputEl = getElement<HTMLInputElement>('inputPassword');
  const outputEl = getElement<HTMLInputElement>('passwordText');
  inputEl.value = '';
  outputEl.value = '';
  outputEl.placeholder = '输入后自动生成';
  inputEl.focus();
}

function toggleSaltPanel(forceOpen?: boolean): void {
  const panel = getElement<HTMLElement>('saltPanel');
  const pill = getElement<HTMLButtonElement>('saltToggleBtn');
  const isOpen = forceOpen ?? panel.hidden;
  panel.hidden = !isOpen;
  pill.setAttribute('aria-expanded', String(isOpen));
  if (isOpen) {
    const saltInput = getElement<HTMLInputElement>('personalSaltInput');
    saltInput.value = activePersonalSalt;
    saltInput.focus();
  }
}

async function applyPersonalSalt(): Promise<void> {
  const saltInput = getElement<HTMLInputElement>('personalSaltInput');
  const rememberCheckbox = getElement<HTMLInputElement>('rememberSaltCheckbox');

  const normalized = normalizePersonalSalt(saltInput.value);
  activePersonalSalt = normalized;

  if (rememberCheckbox.checked) {
    persistPersonalSalt(normalized);
  } else {
    persistPersonalSalt('');
  }

  updateSaltBadge();
  toggleSaltPanel(false);
  await recomputeOutput();

  if (normalized.length > 0) {
    showToast(
      rememberCheckbox.checked
        ? '已启用个人暗盐 (v2) 并保存到本机'
        : '已启用个人暗盐 (v2 · 仅本次页面有效)'
    );
  } else {
    showToast('已关闭个人暗盐，恢复 v1 模式');
  }
}

async function clearPersonalSalt(): Promise<void> {
  const saltInput = getElement<HTMLInputElement>('personalSaltInput');
  saltInput.value = '';
  activePersonalSalt = '';
  persistPersonalSalt('');
  updateSaltBadge();
  toggleSaltPanel(false);
  await recomputeOutput();
  showToast('已清除个人暗盐，恢复 v1 模式');
}

function handleInitialRoute(): void {
  const rawPath = window.location.pathname.replace(/^\/+|\/+$/g, '');
  if (!rawPath || rawPath === 'index.html') {
    return;
  }

  const decoded = decodeURIComponent(rawPath);
  if (decoded === 'random') {
    void generateRandomInput(false);
  } else {
    const inputEl = getElement<HTMLInputElement>('inputPassword');
    inputEl.value = decoded;
    void recomputeOutput(decoded);
  }
}

function bindEvents(): void {
  const inputEl = getElement<HTMLInputElement>('inputPassword');
  const outputEl = getElement<HTMLInputElement>('passwordText');
  const randomBtn = getElement<HTMLButtonElement>('randomBtn');
  const clearBtn = getElement<HTMLButtonElement>('clearIcon');
  const copyBtn = getElement<HTMLButtonElement>('copyIcon');
  const charsetBtn = getElement<HTMLButtonElement>('charsetToggleBtn');
  const clearHistoryBtn = getElement<HTMLButtonElement>('clearHistoryBtn');
  const saltToggleBtn = getElement<HTMLButtonElement>('saltToggleBtn');
  const saltInput = getElement<HTMLInputElement>('personalSaltInput');
  const toggleSaltVisibilityBtn = getElement<HTMLButtonElement>('toggleSaltVisibilityBtn');
  const saveSaltBtn = getElement<HTMLButtonElement>('saveSaltBtn');
  const clearSaltBtn = getElement<HTMLButtonElement>('clearSaltBtn');

  inputEl.addEventListener('keydown', (e: KeyboardEvent) => {
    if (e.key === 'Enter') {
      void handleCopy();
    }
  });

  inputEl.addEventListener('input', () => {
    const value = inputEl.value.trim();

    window.clearTimeout(inputDebounceTimer);
    const delay = resolveCryptoMode(activePersonalSalt) === 'v2' ? 120 : 0;
    if (delay === 0) {
      void recomputeOutput(value);
    } else {
      inputDebounceTimer = window.setTimeout(() => {
        void recomputeOutput(value);
      }, delay);
    }

    window.clearTimeout(historyTimer);
    if (value.length > 0) {
      historyTimer = window.setTimeout(() => {
        addToHistory(value);
      }, 1000);
    }
  });

  outputEl.addEventListener('click', () => {
    void handleCopy();
  });

  randomBtn.addEventListener('click', () => {
    void generateRandomInput(true);
  });

  clearBtn.addEventListener('click', clearFields);
  copyBtn.addEventListener('click', () => {
    void handleCopy();
  });

  charsetBtn.addEventListener('click', () => {
    currentVersion = currentVersion === 'old' ? 'new' : 'old';
    updateCharsetLabel();
    void recomputeOutput();
  });

  clearHistoryBtn.addEventListener('click', clearHistory);

  saltToggleBtn.addEventListener('click', () => {
    toggleSaltPanel();
  });

  saltInput.addEventListener('keydown', (e: KeyboardEvent) => {
    if (e.key === 'Enter') {
      void applyPersonalSalt();
    } else if (e.key === 'Escape') {
      toggleSaltPanel(false);
    }
  });

  toggleSaltVisibilityBtn.addEventListener('click', () => {
    const isPassword = saltInput.type === 'password';
    saltInput.type = isPassword ? 'text' : 'password';
    toggleSaltVisibilityBtn.textContent = isPassword ? '隐藏' : '显示';
  });

  saveSaltBtn.addEventListener('click', () => {
    void applyPersonalSalt();
  });

  clearSaltBtn.addEventListener('click', () => {
    void clearPersonalSalt();
  });
}

function init(): void {
  activePersonalSalt = loadSavedPersonalSalt();
  const rememberCheckbox = getElement<HTMLInputElement>('rememberSaltCheckbox');
  rememberCheckbox.checked = true;

  updateSaltBadge();
  updateCharsetLabel();
  updateHistoryDisplay();
  bindEvents();
  handleInitialRoute();
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', init);
} else {
  init();
}
