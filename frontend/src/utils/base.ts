// 部署基础路径。由构建时的 Vite base 决定（见 vite.config.ts 的 VITE_BASE_PATH）：
//   根路径部署（默认）      -> BASE_PATH = ''
//   子路径部署 /meal/       -> BASE_PATH = '/meal'
//
// 所有「根相对」的地址都必须经过这里，否则挂到子路径下会打到别人的命名空间：
// /assets、/images、/api 在同一个域名的根下是所有项目共享的。
export const BASE_PATH = import.meta.env.BASE_URL.replace(/\/$/, '')

// 后端 API 前缀。默认跟随部署路径；需要直连某个后端时用 VITE_API_BASE_URL 覆盖
export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || BASE_PATH

/** 把根相对路径拼上部署前缀：withBase('/images/a.png') -> '/meal/images/a.png' */
export const withBase = (path: string): string =>
  `${BASE_PATH}/${path.replace(/^\//, '')}`
