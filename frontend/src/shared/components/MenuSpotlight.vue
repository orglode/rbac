<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import MenuIcon from '@/shared/components/MenuIcon.vue'

export type SpotlightItem = {
  id: number
  name: string
  path: string
  icon?: string
  parentName: string
  parentIcon?: string
}

const user = useUserStore()
const router = useRouter()
const isMac = /Mac|iPhone|iPad/.test(navigator.platform)
const modKeyLabel = isMac ? '⌘K' : 'Ctrl K'

const visible = ref(false)
const keyword = ref('')
const activeIndex = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)
const listRef = ref<HTMLElement | null>(null)

/** 仅来自当前角色菜单：二级叶子 + 无子级的一级入口（如智能工单） */
const flatMenus = computed<SpotlightItem[]>(() => {
  const items: SpotlightItem[] = [
    {
      id: 0,
      name: '首页',
      path: '/dashboard',
      icon: 'Odometer',
      parentName: '系统',
      parentIcon: 'HomeFilled',
    },
  ]
  for (const top of user.menus) {
    const children = top.child_page || []
    if (children.length === 0 && top.page_path) {
      items.push({
        id: top.page_id,
        name: top.page_name,
        path: top.page_path,
        icon: top.icon,
        parentName: top.page_name,
        parentIcon: top.icon,
      })
      continue
    }
    for (const child of children) {
      if (!child.page_path) continue
      items.push({
        id: child.page_id,
        name: child.page_name,
        path: child.page_path,
        icon: child.icon,
        parentName: top.page_name,
        parentIcon: top.icon,
      })
    }
  }
  return items
})

const filtered = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) return flatMenus.value
  return flatMenus.value.filter((item) => {
    const hay = `${item.parentName} ${item.name} ${item.path}`.toLowerCase()
    return hay.includes(q)
  })
})

/** 按一级分组，便于树状展示 */
const grouped = computed(() => {
  const map = new Map<string, { parentName: string; parentIcon?: string; items: SpotlightItem[] }>()
  for (const item of filtered.value) {
    const key = item.parentName
    if (!map.has(key)) {
      map.set(key, { parentName: item.parentName, parentIcon: item.parentIcon, items: [] })
    }
    map.get(key)!.items.push(item)
  }
  return [...map.values()]
})

const flatFiltered = computed(() => filtered.value)

watch(filtered, () => {
  activeIndex.value = 0
})

watch(visible, async (v) => {
  if (v) {
    keyword.value = ''
    activeIndex.value = 0
    await nextTick()
    inputRef.value?.focus()
  }
})

function open() {
  visible.value = true
}

function close() {
  visible.value = false
  keyword.value = ''
}

function toggle() {
  if (visible.value) close()
  else open()
}

function go(item: SpotlightItem) {
  // 二次校验：禁止逃逸到角色没有的菜单
  if (!user.canNavigate(item.path)) return
  close()
  void router.push(item.path)
}

function onSelectActive() {
  const item = flatFiltered.value[activeIndex.value]
  if (item) go(item)
}

function moveActive(delta: number) {
  const len = flatFiltered.value.length
  if (len === 0) return
  activeIndex.value = (activeIndex.value + delta + len) % len
  nextTick(() => {
    const el = listRef.value?.querySelector<HTMLElement>(`[data-idx="${activeIndex.value}"]`)
    el?.scrollIntoView({ block: 'nearest' })
  })
}

function onKeydown(e: KeyboardEvent) {
  const isModK = (e.metaKey || e.ctrlKey) && (e.key === 'k' || e.key === 'K')
  if (isModK) {
    e.preventDefault()
    toggle()
    return
  }
  if (!visible.value) return
  if (e.key === 'Escape') {
    e.preventDefault()
    close()
    return
  }
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    moveActive(1)
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    moveActive(-1)
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    onSelectActive()
  }
}

function flatIndexOf(item: SpotlightItem) {
  return flatFiltered.value.findIndex((x) => x.id === item.id && x.path === item.path)
}

function highlight(text: string) {
  const q = keyword.value.trim()
  if (!q) return text
  const i = text.toLowerCase().indexOf(q.toLowerCase())
  if (i < 0) return text
  return (
    text.slice(0, i) +
    '<mark>' +
    text.slice(i, i + q.length) +
    '</mark>' +
    text.slice(i + q.length)
  )
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
})

defineExpose({ open, close, toggle })
</script>

<template>
  <button type="button" class="spotlight-trigger" @click="open">
    <el-icon :size="14"><Search /></el-icon>
    <span class="trigger-text">搜索菜单</span>
    <kbd class="kbd">{{ modKeyLabel }}</kbd>
  </button>

  <Teleport to="body">
    <Transition name="spotlight">
      <div v-if="visible" class="spotlight-root" @mousedown.self="close">
        <div class="spotlight-panel" role="dialog" aria-label="菜单搜索">
          <div class="spotlight-input-wrap">
            <el-icon :size="20" class="search-ico"><Search /></el-icon>
            <input
              ref="inputRef"
              v-model="keyword"
              class="spotlight-input"
              type="search"
              autocomplete="off"
              placeholder="搜索菜单名称…"
              @keydown.down.prevent="moveActive(1)"
              @keydown.up.prevent="moveActive(-1)"
              @keydown.enter.prevent="onSelectActive"
            />
            <kbd class="kbd muted">ESC</kbd>
          </div>

          <div ref="listRef" class="spotlight-body">
            <template v-if="grouped.length">
              <div v-for="group in grouped" :key="group.parentName" class="tree-group">
                <div class="tree-parent">
                  <MenuIcon :name="group.parentIcon" fallback="Folder" :size="14" />
                  <span>{{ group.parentName }}</span>
                </div>
                <button
                  v-for="item in group.items"
                  :key="`${item.id}-${item.path}`"
                  type="button"
                  class="tree-leaf"
                  :class="{ active: flatIndexOf(item) === activeIndex }"
                  :data-idx="flatIndexOf(item)"
                  @mouseenter="activeIndex = flatIndexOf(item)"
                  @click="go(item)"
                >
                  <span class="tree-branch" />
                  <MenuIcon :name="item.icon" fallback="Document" :size="16" />
                  <span class="leaf-name" v-html="highlight(item.name)" />
                  <span class="leaf-path">{{ item.path }}</span>
                </button>
              </div>
            </template>
            <div v-else class="empty">无匹配菜单</div>
          </div>

          <div class="spotlight-foot">
            <span><kbd class="kbd sm">↑</kbd><kbd class="kbd sm">↓</kbd> 选择</span>
            <span><kbd class="kbd sm">↵</kbd> 跳转</span>
            <span><kbd class="kbd sm">esc</kbd> 关闭</span>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.spotlight-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 32px;
  padding: 0 10px 0 12px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  background: #f5f7fa;
  color: #909399;
  cursor: pointer;
  font-size: 13px;
  transition: background 0.15s, border-color 0.15s;
}
.spotlight-trigger:hover {
  background: #eef1f6;
  border-color: #dcdfe6;
  color: #606266;
}
.trigger-text {
  min-width: 56px;
  text-align: left;
}
.kbd {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 20px;
  padding: 0 5px;
  border-radius: 4px;
  border: 1px solid #dcdfe6;
  background: #fff;
  color: #909399;
  font-size: 11px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  line-height: 1;
}
.kbd.muted {
  background: transparent;
  border-color: #e4e7ed;
}
.kbd.sm {
  min-width: 18px;
  height: 18px;
  margin: 0 2px;
  font-size: 10px;
}

.spotlight-root {
  position: fixed;
  inset: 0;
  z-index: 4000;
  display: flex;
  justify-content: center;
  padding-top: min(18vh, 140px);
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(6px);
}
.spotlight-panel {
  width: min(560px, calc(100vw - 32px));
  max-height: min(68vh, 520px);
  display: flex;
  flex-direction: column;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.96);
  box-shadow:
    0 0 0 1px rgba(0, 0, 0, 0.04),
    0 24px 64px rgba(0, 0, 0, 0.28);
  overflow: hidden;
}
.spotlight-input-wrap {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  border-bottom: 1px solid #ebeef5;
}
.search-ico {
  color: #909399;
  flex-shrink: 0;
}
.spotlight-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  font-size: 16px;
  color: #303133;
  caret-color: #409eff;
}
.spotlight-input::placeholder {
  color: #c0c4cc;
}
.spotlight-body {
  flex: 1;
  overflow: auto;
  padding: 8px;
}
.tree-group + .tree-group {
  margin-top: 6px;
}
.tree-parent {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 6px 10px 4px;
  color: #909399;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
}
.tree-leaf {
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
  gap: 4px;
  margin: 2px 0;
  padding: 10px 12px 10px 28px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: #303133;
  cursor: pointer;
  text-align: left;
  font-size: 14px;
}
.tree-branch {
  position: absolute;
  left: 16px;
  top: 0;
  bottom: 0;
  width: 1px;
  background: #e4e7ed;
}
.tree-leaf:hover,
.tree-leaf.active {
  background: #ecf5ff;
  color: #409eff;
}
.leaf-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.leaf-name :deep(mark) {
  background: #fdf6ec;
  color: #e6a23c;
  border-radius: 2px;
  padding: 0 1px;
}
.leaf-path {
  margin-left: 8px;
  color: #c0c4cc;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
.tree-leaf.active .leaf-path,
.tree-leaf:hover .leaf-path {
  color: #a0cfff;
}
.empty {
  padding: 36px 16px;
  text-align: center;
  color: #909399;
  font-size: 14px;
}
.spotlight-foot {
  display: flex;
  gap: 16px;
  padding: 8px 14px;
  border-top: 1px solid #ebeef5;
  color: #909399;
  font-size: 12px;
  background: #fafafa;
}

.spotlight-enter-active,
.spotlight-leave-active {
  transition: opacity 0.15s ease;
}
.spotlight-enter-active .spotlight-panel,
.spotlight-leave-active .spotlight-panel {
  transition: transform 0.15s ease, opacity 0.15s ease;
}
.spotlight-enter-from,
.spotlight-leave-to {
  opacity: 0;
}
.spotlight-enter-from .spotlight-panel,
.spotlight-leave-to .spotlight-panel {
  opacity: 0;
  transform: translateY(-8px) scale(0.98);
}
</style>
