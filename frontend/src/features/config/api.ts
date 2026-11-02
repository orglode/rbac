import { request } from '@/shared/http/request'
import type { PageResult } from '@/shared/types/api'

export interface SystemConfig {
  id: number
  config_key: string
  config_value: string
  remark: string
  updater_id: number
  updater_name: string
  updater_account: string
  create_time: number
  update_time: number
}

export interface SystemConfigQuery {
  page: number
  size: number
  config_key?: string
  remark?: string
}

export function fetchConfigList(params: SystemConfigQuery) {
  return request<PageResult<SystemConfig>>({
    url: '/api/admin/config',
    method: 'get',
    params,
  })
}

export function fetchConfigByKey(key: string) {
  return request<SystemConfig>({
    url: `/api/admin/config/key/${encodeURIComponent(key)}`,
    method: 'get',
  })
}

export function createConfig(data: { config_key: string; config_value: string; remark?: string }) {
  return request({ url: '/api/admin/config', method: 'post', data })
}

export function updateConfig(id: number, data: { config_value: string; remark?: string }) {
  return request({ url: `/api/admin/config/${id}`, method: 'put', data })
}

export function deleteConfig(id: number) {
  return request({ url: `/api/admin/config/${id}`, method: 'delete' })
}
