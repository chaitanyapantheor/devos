import "@testing-library/jest-dom"

// jsdom 26+ requires --localstorage-file to enable localStorage.
// Provide a simple in-memory implementation for tests.
const localStorageData: Record<string, string> = {}
const localStorageMock: Storage = {
  getItem: (key) => localStorageData[key] ?? null,
  setItem: (key, value) => { localStorageData[key] = String(value) },
  removeItem: (key) => { delete localStorageData[key] },
  clear: () => { Object.keys(localStorageData).forEach((k) => delete localStorageData[k]) },
  get length() { return Object.keys(localStorageData).length },
  key: (index) => Object.keys(localStorageData)[index] ?? null,
}
Object.defineProperty(window, "localStorage", { value: localStorageMock, writable: true })
