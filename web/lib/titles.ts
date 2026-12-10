/** 应用名称，用于浏览器标题。 */
export const APP_NAME = "Ten Admin";

/** 格式化浏览器标题。 */
export function formatDocumentTitle(title?: string | null) {
  return title ? `${title} · ${APP_NAME}` : `${APP_NAME} 管理后台`;
}
