<template>
  <div>
    <div class="gva-table-box">
      <el-tabs v-model="activeTab">
        <!-- 反馈处理 -->
        <el-tab-pane label="反馈处理" name="feedback">
          <div class="gva-search-box">
            <el-form :inline="true" :model="search">
              <el-form-item label="筛选">
                <el-select v-model="search.filter" style="width: 150px">
                  <el-option label="全部" value="all" />
                  <el-option label="不展示" value="hidden" />
                  <el-option label="公开展示" value="public" />
                  <el-option label="仅提问者" value="private" />
                  <el-option label="待处理" value="pending" />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" icon="search" @click="load">刷新</el-button>
              </el-form-item>
            </el-form>
          </div>

          <div style="margin: 0 0 12px 0; color: #909399; font-size: 13px">
            共 {{ stats.total }} 条 · 公开展示 {{ counts.public }} · 仅提问者 {{ counts.private }} · 不展示 {{ counts.hidden }}
          </div>

          <el-table :data="visibleList" style="width: 100%" row-key="ID" v-loading="loading">
            <el-table-column align="left" label="发起" prop="date" width="80" />
            <el-table-column align="left" label="来源页面" prop="source" min-width="240" show-overflow-tooltip>
              <template #default="scope">
                <span :title="scope.row.source || ''" style="color: #606266">
                  {{ sourceText(scope.row.source) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column align="left" label="玩家问题" prop="q" min-width="220" show-overflow-tooltip />
            <el-table-column align="left" label="我的回答" prop="a" min-width="200" show-overflow-tooltip />
            <el-table-column align="left" label="展示范围" width="110">
              <template #default="scope">
                <el-tag :type="displayType(scope.row)" size="small">{{ displayText(scope.row) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column align="left" label="状态" width="100">
              <template #default="scope">
                <el-tag :type="statusType(scope.row.status)" size="small">{{ statusText(scope.row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column align="left" label="openid" width="115">
              <template #default="scope">
                <span :title="scope.row.openid || ''" style="font-family: monospace; font-size: 12px; color: #606266; cursor: pointer" @click="copyOpenid(scope.row.openid)">
                  {{ scope.row.openid ? scope.row.openid.slice(0, 8) + '…' : '—' }}
                </span>
              </template>
            </el-table-column>
            <el-table-column align="left" label="标签" prop="tag" width="80" show-overflow-tooltip />
            <el-table-column align="left" label="操作" width="140" fixed="right">
              <template #default="scope">
                <el-button type="primary" link icon="edit" @click="openEdit(scope.row)">处理</el-button>
                <el-popover :visible="scope.row.confirmDel" placement="top" width="180">
                  <p>删除这条问题？回答会一起删除，且不可恢复。</p>
                  <div style="text-align: right; margin-top: 8px">
                    <el-button link @click="scope.row.confirmDel = false">取消</el-button>
                    <el-button type="danger" @click="doDelete(scope.row, 'item')">删除</el-button>
                  </div>
                  <template #reference>
                    <el-button type="danger" link icon="delete" @click="scope.row.confirmDel = true">删除</el-button>
                  </template>
                </el-popover>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <!-- 置顶公告 -->
        <el-tab-pane label="置顶公告" name="notice">
          <div class="gva-btn-list" style="display: flex; gap: 10px; align-items: center; margin-bottom: 14px">
            <el-input v-model="newNotice" placeholder="输入公告内容，会置顶显示在游戏反馈墙最上方" style="max-width: 480px" />
            <el-button type="primary" icon="plus" :loading="addingNotice" @click="doAddNotice">添加公告</el-button>
          </div>
          <el-table :data="notices" style="width: 100%" v-loading="noticeLoading">
            <el-table-column align="left" label="日期" prop="date" width="100" />
            <el-table-column align="left" label="公告内容" prop="text" min-width="400" show-overflow-tooltip />
            <el-table-column align="left" label="操作" width="100">
              <template #default="scope">
                <el-popover :visible="scope.row.confirm" placement="top" width="160">
                  <p>确定删除这条公告吗？</p>
                  <div style="text-align: right; margin-top: 8px">
                    <el-button link @click="scope.row.confirm = false">取消</el-button>
                    <el-button type="primary" @click="doDeleteNotice(scope.row)">确定</el-button>
                  </div>
                  <template #reference>
                    <el-button type="danger" link icon="delete" @click="scope.row.confirm = true">删除</el-button>
                  </template>
                </el-popover>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </div>

    <el-dialog v-model="dialog" title="处理反馈" width="560px" destroy-on-close>
      <template v-if="editing">
        <div style="margin-bottom: 14px">
          <div style="color: #909399; font-size: 12px; margin-bottom: 4px">来源页面</div>
          <div style="line-height: 1.6; color: #606266">{{ sourceText(editing.source) }}</div>
        </div>
        <div style="margin-bottom: 14px">
          <div style="color: #909399; font-size: 12px; margin-bottom: 4px">玩家问题</div>
          <div style="line-height: 1.6">{{ editing.q }}</div>
        </div>
        <el-form label-width="76px">
          <el-form-item label="我的回答">
            <el-input v-model="form.a" type="textarea" :rows="3" placeholder="可不填；只设置标签和状态也可以" />
          </el-form-item>
          <el-form-item label="展示范围">
            <el-radio-group v-model="form.display">
              <el-radio-button label="hidden">不展示</el-radio-button>
              <el-radio-button label="public">公开展示</el-radio-button>
              <el-radio-button label="private">仅提问者可见</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <div style="margin: -6px 0 10px 76px; color: #909399; font-size: 12px">
            默认不展示。选好后小程序端按此显示：不展示=谁都看不到；公开展示=所有人可见；仅提问者可见=只有提问者能看到。
          </div>
          <el-form-item label="状态">
            <el-select v-model="form.status" style="width: 100%">
              <el-option label="待处理" value="pending" />
              <el-option label="处理中" value="doing" />
              <el-option label="处理完成" value="done" />
            </el-select>
          </el-form-item>
          <el-form-item label="标签">
            <el-input v-model="form.tag" placeholder="可选，如：玩法 / 广告" />
          </el-form-item>
        </el-form>
      </template>
      <template #footer>
        <div style="display: flex; align-items: center; flex-wrap: wrap; gap: 6px">
          <el-button v-if="editing && editing.a" type="danger" link @click="doDelete(editing, 'answer')">删除回答</el-button>
          <el-popover :visible="confirmDelInDialog" placement="top" width="180">
            <p>删除这条问题？回答会一起删除，且不可恢复。</p>
            <div style="text-align: right; margin-top: 8px">
              <el-button link @click="confirmDelInDialog = false">取消</el-button>
              <el-button type="danger" @click="confirmDelInDialog = false; doDelete(editing, 'item')">删除</el-button>
            </div>
            <template #reference>
              <el-button type="danger" link icon="delete" @click="confirmDelInDialog = true">删除问题</el-button>
            </template>
          </el-popover>
          <div style="flex: 1"></div>
          <el-button @click="dialog = false">取消</el-button>
          <el-button type="primary" :loading="saving" @click="doSave">保存</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  getFeedbackList, saveFeedback, deleteFeedback,
  getFeedbackNotices, addFeedbackNotice, deleteFeedbackNotice
} from '@/api/miniProgram'
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'

defineOptions({ name: 'FeedbackManage' })

const activeTab = ref('feedback')
const loading = ref(false)
const saving = ref(false)
const list = ref([])
const stats = reactive({ total: 0, shown: 0 })
const search = reactive({ filter: 'all' })
const dialog = ref(false)
const editing = ref(null)
const confirmDelInDialog = ref(false)
const form = reactive({ a: '', display: 'hidden', status: 'pending', tag: '' })

// 是否展示：后端 show 为指针，历史数据可能缺省 → 视为已展示
const isShown = (r) => r.show === undefined || r.show === null ? true : !!r.show
// 三态：不展示 / 公开展示 / 仅提问者可见
const displayOf = (r) => !isShown(r) ? 'hidden' : ((r.visibility || 'public') === 'private' ? 'private' : 'public')
const displayText = (r) => ({ hidden: '不展示', public: '公开展示', private: '仅提问者' }[displayOf(r)])
const displayType = (r) => ({ hidden: 'warning', public: 'success', private: 'info' }[displayOf(r)])
const counts = computed(() => {
  const c = { public: 0, private: 0, hidden: 0 }
  list.value.forEach(r => { c[displayOf(r)]++ })
  return c
})

const visibleList = computed(() => {
  const f = search.filter
  if (f === 'hidden' || f === 'public' || f === 'private') return list.value.filter(r => displayOf(r) === f)
  if (f === 'pending') return list.value.filter(r => r.status === 'pending')
  return list.value
})

const load = async () => {
  loading.value = true
  try {
    const res = await getFeedbackList()
    if (res.code === 0) {
      list.value = res.data.list || []
      stats.total = res.data.total || 0
      stats.shown = res.data.shown || 0
    }
  } finally { loading.value = false }
}
load()

const notices = ref([])
const noticeLoading = ref(false)
const newNotice = ref('')
const addingNotice = ref(false)
const loadNotices = async () => {
  noticeLoading.value = true
  try {
    const res = await getFeedbackNotices()
    if (res.code === 0) notices.value = res.data.list || []
  } finally { noticeLoading.value = false }
}
watch(activeTab, v => { if (v === 'notice') loadNotices() })

const doAddNotice = async () => {
  if (!newNotice.value.trim()) { ElMessage.warning('请输入公告内容'); return }
  addingNotice.value = true
  try {
    const res = await addFeedbackNotice({ text: newNotice.value })
    if (res.code === 0) { ElMessage.success('已添加'); newNotice.value = ''; await loadNotices() }
    else ElMessage.error(res.msg || '添加失败')
  } finally { addingNotice.value = false }
}
const doDeleteNotice = async (row) => {
  const res = await deleteFeedbackNotice({ id: row.ID || row.id })
  if (res.code === 0) { ElMessage.success('已删除'); await loadNotices() }
  else ElMessage.error(res.msg || '删除失败')
}

const openEdit = (row) => {
  editing.value = row
  confirmDelInDialog.value = false
  form.a = row.a || ''
  form.display = displayOf(row)
  form.status = ['pending', 'doing', 'done'].includes(row.status) ? row.status : 'pending'
  form.tag = row.tag || ''
  dialog.value = true
}
const doSave = async () => {
  if (!editing.value) return
  saving.value = true
  try {
    // 三选一 → show/visibility 两个字段：不展示=false；公开=true+public；仅提问者=true+private
    const show = form.display !== 'hidden'
    const visibility = form.display === 'private' ? 'private' : 'public'
    const res = await saveFeedback({
      id: editing.value.id, a: form.a, visibility,
      status: form.status, tag: form.tag, show
    })
    if (res.code === 0) { ElMessage.success('保存成功'); dialog.value = false; await load() }
    else ElMessage.error(res.msg || '保存失败')
  } finally { saving.value = false }
}

// 删除：scope=item 删整条；scope=answer 只删回答（问题保留）
const doDelete = async (row, scope) => {
  if (!row) return
  const res = await deleteFeedback({ id: row.id, scope })
  if (res.code === 0) {
    ElMessage.success(scope === 'item' ? '问题已删除' : '回答已删除')
    if (scope === 'item' && editing.value && editing.value.id === row.id) dialog.value = false
    if (scope === 'answer') form.a = ''   // 弹窗内同步清空回答框
    await load()
  } else ElMessage.error(res.msg || '删除失败')
}

const copyOpenid = async (openid) => {
  if (!openid) return
  try { await navigator.clipboard.writeText(openid); ElMessage.success('已复制') }
  catch (e) { ElMessage.info(openid) }
}
// 来源展示：新版传中文页面名原样显示；旧版英文代号翻译成中文；空显示未记录
const sourceText = (s) => {
  if (!s) return '—'
  const map = { home: '反馈墙', feedback: '反馈墙', bgbick: '选背景页', bgpick: '选背景页', result: '结算页' }
  return map[s] || s
}
const statusText = (s) => ({ pending: '待处理', doing: '处理中', done: '处理完成' }[s] || '待处理')
const statusType = (s) => ({ pending: 'info', doing: 'warning', done: 'success' }[s] || 'info')
</script>

<style scoped>
.gva-table-box { background: #fff; padding: 18px; border-radius: 4px; }
</style>
