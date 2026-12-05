// 后端已从 unix 时间戳迁移为 ISO 时间字符串（created_at/updated_at/last_login_at/read_at）
// 函数名保留 formatUnix 以减少调用方改动；参数同时兼容旧的秒级时间戳
export function formatUnix(ts?: number | string): string {
  if (!ts) return '-'
  const d = typeof ts === 'number' ? new Date(ts * 1000) : new Date(ts)
  if (isNaN(d.getTime())) return '-'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}
