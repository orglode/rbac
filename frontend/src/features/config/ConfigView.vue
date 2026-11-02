<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { formatUnix } from '@/shared/utils/time'
import PageBreadcrumb from '@/shared/components/PageBreadcrumb.vue'
import { useUserStore } from '@/stores/user'
import {
  createConfig,
  deleteConfig,
  fetchConfigList,
  updateConfig,
  type SystemConfig,
} from './api'

const user = useUserStore()
const path = '/system/config'
const can = (code: string) => user.can(path, code)

const loading = ref(false)
const list = ref<SystemConfig[]>([])
const total = ref(0)
const query = reactive({
  page: 1,
  size: 20,
  config_key: '',
  remark: '',
})

const dialogVisible = ref(false)
const dialogTitle = ref('新增配置')
const formRef = ref<FormInstance>()
const form = reactive({
  id: 0,
  config_key: '',
  config_value: '',
  remark: '',
})

const rules: FormRules = {
  config_key: [{ required: true, message: '请输入配置键', trigger: 'blur' }],
}

async function load() {
  loading.value = true
  try {
    const data = await fetchConfigList({
      page: query.page,
      size: query.size,
      config_key: query.config_key || undefined,
      remark: query.remark || undefined,
    })
    list.value = data?.list || []
    total.value = data?.total || 0
  } finally {
    loading.value = false
  }
}

function onSearch() {
  query.page = 1
  void load()
}

function onReset() {
  query.config_key = ''
  query.remark = ''
  query.page = 1
  void load()
}

function openCreate() {
  dialogTitle.value = '新增配置'
  Object.assign(form, { id: 0, config_key: '', config_value: '', remark: '' })
  dialogVisible.value = true
}

function openEdit(row: SystemConfig) {
  dialogTitle.value = '编辑配置'
  Object.assign(form, {
    id: row.id,
    config_key: row.config_key,
    config_value: row.config_value,
    remark: row.remark,
  })
  dialogVisible.value = true
}

async function submit() {
  await formRef.value?.validate()
  if (form.id) {
    await updateConfig(form.id, {
      config_value: form.config_value,
      remark: form.remark,
    })
    ElMessage.success('已更新')
  } else {
    await createConfig({
      config_key: form.config_key.trim(),
      config_value: form.config_value,
      remark: form.remark,
    })
    ElMessage.success('已创建')
  }
  dialogVisible.value = false
  await load()
}

async function onDelete(row: SystemConfig) {
  await ElMessageBox.confirm(`确认删除配置「${row.config_key}」？`, '提示', { type: 'warning' })
  await deleteConfig(row.id)
  ElMessage.success('已删除')
  await load()
}

function onPageChange(page: number) {
  query.page = page
  void load()
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div>
    <PageBreadcrumb />
    <el-card shadow="never">
      <div class="filter-panel">
        <el-form :model="query" inline class="filter-form" label-width="72px" @submit.prevent="onSearch">
          <el-form-item label="配置键">
            <el-input
              v-model="query.config_key"
              clearable
              placeholder="模糊匹配"
              @keyup.enter="onSearch"
            />
          </el-form-item>
          <el-form-item label="备注">
            <el-input
              v-model="query.remark"
              clearable
              placeholder="模糊匹配"
              @keyup.enter="onSearch"
            />
          </el-form-item>
          <el-form-item label-width="0">
            <el-button type="primary" native-type="submit">查询</el-button>
            <el-button @click="onReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
      <div class="filter-actions">
        <el-button v-if="can('create')" type="primary" @click="openCreate">新增</el-button>
        <el-button @click="load">刷新</el-button>
      </div>

      <el-table v-loading="loading" :data="list" border stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="config_key" label="配置键" min-width="160" show-overflow-tooltip />
        <el-table-column prop="config_value" label="配置值" min-width="220" show-overflow-tooltip />
        <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
        <el-table-column label="最后修改人" min-width="140">
          <template #default="{ row }">
            <span>{{ row.updater_name || '-' }}</span>
            <span v-if="row.updater_account" class="muted">({{ row.updater_account }})</span>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="170">
          <template #default="{ row }">{{ formatUnix(row.update_time) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button v-if="can('update')" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-if="can('delete')" link type="danger" @click="onDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pager">
        <el-pagination
          background
          layout="total, prev, pager, next"
          :total="total"
          :page-size="query.size"
          :current-page="query.page"
          @current-change="onPageChange"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="520px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="88px">
        <el-form-item label="配置键" prop="config_key">
          <el-input
            v-model="form.config_key"
            :disabled="form.id > 0"
            placeholder="如 site.name"
            maxlength="100"
          />
        </el-form-item>
        <el-form-item label="配置值">
          <el-input
            v-model="form.config_value"
            type="textarea"
            :rows="4"
            placeholder="配置内容"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" placeholder="说明用途" maxlength="255" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.filter-panel {
  margin-bottom: 8px;
}
.filter-actions {
  margin-bottom: 12px;
}
.pager {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
.muted {
  margin-left: 4px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
</style>
