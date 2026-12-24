export const fileSize = (bytes: number, language: string) =>
  (bytes / (bytes < 1e9 ? 1e6 : 1e9)).toLocaleString(language, { maximumFractionDigits: 1 }) +
  (bytes < 1e9 ? ' MB' : ' GB')
