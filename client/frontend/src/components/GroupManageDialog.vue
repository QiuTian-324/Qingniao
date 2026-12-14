<template>
  <el-dialog
    v-model="visible"
    title="管理分组"
    width="420px"
    align-center
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <div class="group-manage">
      <div class="group-manage__new">
        <el-input
          v-model="newName"
          maxlength="32"
          placeholder="输入新分组名称"
          :prefix-icon="Plus"
          @keyup.enter="create"
        />
        <el-button type="primary" :loading="creating" @click="create">新建</el-button>
      </div>

      <div class="group-manage__list im-scroll">
        <div class="group-manage__row is-default">
          <span class="group-manage__name">我的好友</span>
          <el-tag size="small" type="info" effect="plain">默认</el-tag>
        </div>
        <div v-for="g in editableGroups" :key="g.name" class="group-manage__row">
          <template v-if="editing === g.name">
            <el-input
              v-model="editValue"
              size="small"
              maxlength="32"
              @keyup.enter="saveEdit(g.name)"
            />
            <el-button size="small" type="primary" :loading="saving" @click="saveEdit(g.name)">保存</el-button>
            <el-button size="small" @click="editing = ''">取消</el-button>
          </template>
          <template v-else>
            <span class="group-manage__name">{{ g.name }}</span>
            <el-button size="small" text :icon="Edit" @click="startEdit(g.name)" />
            <el-button size="small" text type="danger" :icon="Delete" @click="remove(g.name)" />
          </template>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="visible = false">完成</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Edit, Plus } from '@element-plus/icons-vue'
import { useFriendStore } from '@/stores/friend'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: boolean): void }>()

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v)
})

const friendStore = useFriendStore()
const newName = ref('')
const creating = ref(false)
const saving = ref(false)
const editing = ref('')
const editValue = ref('')

const editableGroups = computed(() =>
  friendStore.groups.filter((g) => g.name !== '我的好友')
)

watch(visible, (v) => {
  if (v) friendStore.loadGroups().catch(() => {})
})

async function create() {
  const name = newName.value.trim()
  if (!name) {
    ElMessage.warning('请输入分组名称')
    return
  }
  creating.value = true
  try {
    await friendStore.addGroup(name)
    newName.value = ''
    ElMessage.success('分组已创建')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    creating.value = false
  }
}

function startEdit(name: string) {
  editing.value = name
  editValue.value = name
}

async function saveEdit(oldName: string) {
  const name = editValue.value.trim()
  if (!name) {
    ElMessage.warning('分组名称不能为空')
    return
  }
  if (name === oldName) {
    editing.value = ''
    return
  }
  saving.value = true
  try {
    await friendStore.editGroup(oldName, name)
    editing.value = ''
    ElMessage.success('分组已重命名')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function remove(name: string) {
  try {
    await ElMessageBox.confirm(
      `删除分组「${name}」后，组内好友会移回「我的好友」。确定删除吗？`,
      '删除分组',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  try {
    await friendStore.removeGroup(name)
    ElMessage.success('分组已删除')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function onClosed() {
  newName.value = ''
  editing.value = ''
  editValue.value = ''
}
</script>

<style scoped lang="scss">
.group-manage {
  &__new {
    display: flex;
    gap: 8px;
    margin-bottom: 16px;
  }

  &__list {
    max-height: 320px;
  }

  &__row {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 40px;
    padding: 4px 8px;
    border-radius: var(--im-radius-sm);

    & + & {
      border-top: 1px solid var(--im-divider);
      border-radius: 0;
    }

    &:hover {
      background: var(--im-bg-hover);
    }
  }

  &__name {
    flex: 1;
    min-width: 0;
    font-size: 14px;
    color: var(--im-text-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
