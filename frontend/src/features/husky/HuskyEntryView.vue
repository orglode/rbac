<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { request } from '@/shared/http/request'

const huskyOrigin = (import.meta.env.VITE_HUSKY_ORIGIN || 'http://localhost:8090').replace(/\/$/, '')
const failed = ref(false)
const opening = ref(true)
const blocked = ref(false)
const entryUrl = ref('')

async function open() {
  failed.value = false
  blocked.value = false
  opening.value = true
  entryUrl.value = ''
  try {
    const data = await request<{ code: string; expire_in: number }>({
      url: '/api/admin/sso/issue',
      method: 'post',
    })
    const url = `${huskyOrigin}/sso/entry?code=${encodeURIComponent(data.code)}`
    entryUrl.value = url
    const win = window.open(url, '_blank')
    opening.value = false
    // 弹窗被拦截时 win 为 null，引导用户手动打开
    if (!win) {
      blocked.value = true
    }
  } catch {
    opening.value = false
    failed.value = true
  }
}

onMounted(open)
</script>

<template>
  <div class="husky-entry">
    <div class="card">
      <template v-if="opening">
        <span class="spinner" />
        <p>正在打开智能工单系统…</p>
      </template>
      <template v-else-if="failed">
        <p class="err">获取工单系统入场凭证失败，请重试</p>
        <button class="btn" type="button" @click="open">重试</button>
      </template>
      <template v-else-if="blocked">
        <p class="err">浏览器拦截了新窗口</p>
        <p class="hint">请允许本站弹窗，或点击下方链接进入工单系统</p>
        <a v-if="entryUrl" class="btn link" :href="entryUrl" target="_blank" rel="noopener">
          打开智能工单
        </a>
        <button class="btn ghost" type="button" @click="open">重新获取链接</button>
      </template>
      <template v-else>
        <p>已在新窗口打开智能工单系统。</p>
        <p class="hint">若未弹出，请检查浏览器拦截设置后重试。</p>
        <button class="btn" type="button" @click="open">重新打开</button>
        <a v-if="entryUrl" class="btn ghost link" :href="entryUrl" target="_blank" rel="noopener">
          手动打开
        </a>
      </template>
    </div>
  </div>
</template>

<style scoped>
.husky-entry {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
}
.card {
  text-align: center;
  padding: 40px 48px;
  border-radius: 12px;
  background: var(--el-bg-color, #fff);
  border: 1px solid var(--el-border-color-light, #e4e7ed);
  color: var(--el-text-color-primary, #303133);
  max-width: 420px;
}
.card p {
  margin: 12px 0;
  font-size: 14px;
}
.hint {
  color: var(--el-text-color-secondary, #909399);
  font-size: 13px !important;
}
.err {
  color: var(--el-color-danger, #f56c6c);
}
.spinner {
  display: inline-block;
  width: 22px;
  height: 22px;
  border: 2px solid var(--el-border-color, #dcdfe6);
  border-top-color: var(--el-color-primary, #409eff);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.btn {
  display: inline-block;
  margin: 8px 6px 0;
  padding: 7px 18px;
  font-size: 13px;
  cursor: pointer;
  border-radius: 6px;
  border: 1px solid var(--el-color-primary, #409eff);
  background: var(--el-color-primary, #409eff);
  color: #fff;
  text-decoration: none;
  line-height: 1.4;
}
.btn:hover {
  opacity: 0.9;
}
.btn.ghost {
  background: transparent;
  color: var(--el-color-primary, #409eff);
}
.btn.link {
  box-sizing: border-box;
}
</style>
