const envApiUrl =
  (typeof import.meta !== 'undefined' && (import.meta as any).env?.VITE_API_URL) ||
  (globalThis as any).process?.env?.VITE_API_URL;

// Если VITE_API_URL не задан: в dev-режиме используем относительный путь (''),
// а для тестов или других сред оставляем fallback на localhost:8080
const isDev = typeof import.meta !== 'undefined' && (import.meta as any).env?.DEV;

export const API_BASE =
  envApiUrl !== undefined
    ? String(envApiUrl).replace(/\/$/, '')
    : isDev
      ? ''
      : 'http://localhost:8080';

export const API_URL = `${API_BASE}/api`;
