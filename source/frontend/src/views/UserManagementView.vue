<template>
  <v-container fluid class="pa-4">
    <v-card>
      <!-- タイトル -->
      <v-card-title class="text-h5 font-weight-bold"> ユーザー管理 </v-card-title>

      <v-divider />

      <v-card-text>
        <!-- ユーザー情報 -->
        <div class="text-subtitle-1 font-weight-bold mb-3">ユーザー情報</div>

        <!-- 入力項目 -->
        <v-row dense>
          <!-- ユーザーID -->
          <v-col cols="12" md="6" class="py-1">
            <v-text-field
              v-model="userForm.id"
              label="ユーザーID"
              variant="outlined"
              density="compact"
              hide-details="auto"
              :disabled="isEditMode"
            />
          </v-col>

          <!-- パスワード -->
          <v-col cols="12" md="6" class="py-1">
            <v-text-field
              v-model="userForm.password"
              label="パスワード"
              :type="isPasswordVisible ? 'text' : 'password'"
              :append-inner-icon="isPasswordVisible ? 'mdi-eye' : 'mdi-eye-off'"
              variant="outlined"
              density="compact"
              hide-details="auto"
              @click:append-inner="isPasswordVisible = !isPasswordVisible"
            />
          </v-col>

          <!-- ユーザー名 -->
          <v-col cols="12" md="6" class="py-1">
            <v-text-field
              v-model="userForm.name"
              label="ユーザー名"
              variant="outlined"
              density="compact"
              hide-details="auto"
            />
          </v-col>

          <!-- ユーザー名カナ -->
          <v-col cols="12" md="6" class="py-1">
            <v-text-field
              v-model="userForm.nameKana"
              label="ユーザー名カナ"
              variant="outlined"
              density="compact"
              hide-details="auto"
            />
          </v-col>

          <!-- メールアドレス -->
          <v-col cols="12" md="6" class="py-1">
            <v-text-field
              v-model="userForm.email"
              label="メールアドレス"
              type="email"
              variant="outlined"
              density="compact"
              hide-details="auto"
            />
          </v-col>

          <!-- 有効状態 -->
          <v-col cols="12" md="6" class="py-1">
            <v-select
              v-model="userForm.activeStatus"
              label="有効状態"
              :items="activeStatusItems"
              variant="outlined"
              density="compact"
              hide-details="auto"
            />
          </v-col>

          <!-- コメント -->
          <v-col cols="12" class="py-1">
            <v-textarea
              v-model="userForm.comments"
              label="コメント"
              variant="outlined"
              density="compact"
              rows="2"
              no-resize
              hide-details="auto"
            />
          </v-col>
        </v-row>

        <!-- 操作ボタン -->
        <div class="d-flex flex-wrap ga-2 mt-4 mb-6">
          <!-- 登録ボタン -->
          <v-btn
            color="primary"
            :prepend-icon="isEditMode ? 'mdi-pencil' : 'mdi-plus'"
            :loading="isProcessing"
            @click="isEditMode ? onUpdateButtonClick() : onCreateButtonClick()"
          >
            {{ isEditMode ? '更新' : '登録' }}
          </v-btn>

          <!-- クリアボタン -->
          <v-btn
            variant="outlined"
            prepend-icon="mdi-refresh"
            :disabled="isProcessing"
            @click="onClearButtonClick"
          >
            クリア
          </v-btn>
        </div>

        <v-divider class="mb-4" />

        <!-- ユーザー一覧タイトル -->
        <div class="d-flex align-center mb-3">
          <div class="text-subtitle-1 font-weight-bold">ユーザー一覧</div>

          <v-spacer />

          <div class="text-body-2 text-grey-darken-1">{{ users.length }}件</div>
        </div>

        <!-- ユーザー一覧 -->
        <v-data-table
          :headers="headers"
          :items="users"
          :loading="isLoading"
          item-value="key"
          density="compact"
          class="elevation-1"
          no-data-text="ユーザーが登録されていません"
          loading-text="ユーザー情報を取得しています"
          items-per-page-text="表示件数"
        >
          <!-- 有効状態 -->
          <template #[`item.activeStatus`]="{ item }">
            <v-chip
              :color="item.activeStatus === 1 ? 'success' : 'grey'"
              size="small"
              variant="flat"
            >
              {{ item.activeStatus === 1 ? '有効' : '無効' }}
            </v-chip>
          </template>

          <!-- 操作 -->
          <template #[`item.actions`]="{ item }">
            <v-btn
              color="primary"
              icon="mdi-pencil"
              size="x-small"
              variant="text"
              @click="onEditButtonClick(item)"
            />

            <v-btn
              color="error"
              icon="mdi-delete"
              size="x-small"
              variant="text"
              @click="onTableDeleteButtonClick(item)"
            />
          </template>
        </v-data-table>
      </v-card-text>
    </v-card>

    <!-- 削除確認ダイアログ -->
    <v-dialog v-model="isDeleteDialogVisible" max-width="500" persistent>
      <v-card>
        <v-card-title class="font-weight-bold">ユーザー削除</v-card-title>

        <v-card-text> ユーザー「{{ deleteTargetUser?.name }}」を削除します。 </v-card-text>

        <v-card-actions>
          <v-spacer />

          <v-btn variant="outlined" @click="onDeleteCancelButtonClick"> キャンセル </v-btn>

          <v-btn color="error" :loading="isProcessing" @click="onDeleteConfirmButtonClick">
            削除
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <!-- メッセージ -->
    <v-snackbar v-model="isMessageVisible" :color="messageColor" :timeout="5000">
      {{ message }}
    </v-snackbar>
  </v-container>
</template>

<!-- ####################################################################### -->
<!-- セットアップスクリプト                                                  -->
<!-- ####################################################################### -->
<script setup lang="ts">
// *****************************************************************************
// インポート
// *****************************************************************************

import { computed, onMounted, ref } from 'vue'

import { create, findAll, remove, update } from '@/api/userApi'

import type { CreateUserRequest, UpdateUserRequest } from '@/types/request/userRequest'
import type { User } from '@/types/user'

// *****************************************************************************
// 定数
// *****************************************************************************

/**
 * DataTableヘッダーです。
 */
const headers = [
  {
    title: 'キー',
    key: 'key',
  },
  {
    title: 'ユーザーID',
    key: 'id',
  },
  {
    title: 'ユーザー名',
    key: 'name',
  },
  {
    title: 'ユーザー名カナ',
    key: 'nameKana',
  },
  {
    title: 'メールアドレス',
    key: 'email',
  },
  {
    title: 'コメント',
    key: 'comments',
  },
  {
    title: '有効状態',
    key: 'activeStatus',
    sortable: false,
    align: 'center' as const,
  },
  {
    title: '操作',
    key: 'actions',
    sortable: false,
    align: 'center' as const,
  },
]

/**
 * 有効状態選択項目です。
 */
const activeStatusItems = [
  {
    title: '有効',
    value: 1,
  },
  {
    title: '無効',
    value: 0,
  },
]

// *****************************************************************************
// 変数
// *****************************************************************************

/**
 * ユーザー一覧です。
 */
const users = ref<User[]>([])

/**
 * 選択中のユーザーキーです。
 */
const selectedUserKey = ref<number | null>(null)

/**
 * ユーザー入力情報です。
 */
const userForm = ref<CreateUserRequest>(createInitialUserForm())

/**
 * 一覧取得中フラグです。
 */
const isLoading = ref(false)

/**
 * 処理中フラグです。
 */
const isProcessing = ref(false)

/**
 * パスワード表示フラグです。
 */
const isPasswordVisible = ref(false)

/**
 * 削除確認ダイアログ表示フラグです。
 */
const isDeleteDialogVisible = ref(false)

/**
 * 削除対象ユーザーです。
 */
const deleteTargetUser = ref<User | null>(null)

/**
 * メッセージ表示フラグです。
 */
const isMessageVisible = ref(false)

/**
 * メッセージです。
 */
const message = ref('')

/**
 * メッセージ色です。
 */
const messageColor = ref('success')

// *****************************************************************************
// 算出プロパティ
// *****************************************************************************

/**
 * 編集中か判定します。
 */
const isEditMode = computed(() => selectedUserKey.value !== null)

// *****************************************************************************
// ライフサイクル
// *****************************************************************************

/**
 * 画面表示時
 */
onMounted(async () => {
  await loadUsers()
})

// *****************************************************************************
// イベント
// *****************************************************************************

/**
 * 登録ボタンクリックイベントを処理します。
 */
const onCreateButtonClick = async (): Promise<void> => {
  try {
    isProcessing.value = true

    await create(userForm.value)
    await loadUsers()

    clearUserForm()
    showMessage('ユーザーを登録しました。', 'success')
  } catch (error) {
    console.error(error)
    showMessage('ユーザーの登録に失敗しました。', 'error')
  } finally {
    isProcessing.value = false
  }
}

/**
 * 更新ボタンクリックイベントを処理します。
 */
const onUpdateButtonClick = async (): Promise<void> => {
  if (selectedUserKey.value === null) {
    return
  }

  const request: UpdateUserRequest = {
    password: userForm.value.password,
    name: userForm.value.name,
    nameKana: userForm.value.nameKana,
    email: userForm.value.email,
    comments: userForm.value.comments,
    activeStatus: userForm.value.activeStatus,
    updateUserKey: 1,
  }

  try {
    isProcessing.value = true

    await update(selectedUserKey.value, request)
    await loadUsers()

    clearUserForm()
    showMessage('ユーザーを更新しました。', 'success')
  } catch (error) {
    console.error(error)
    showMessage('ユーザーの更新に失敗しました。', 'error')
  } finally {
    isProcessing.value = false
  }
}

/**
 * 削除ボタンクリックイベントを処理します。
 */
const onDeleteButtonClick = (): void => {
  if (selectedUserKey.value === null) {
    return
  }

  const user = users.value.find((item) => item.key === selectedUserKey.value)
  if (user === undefined) {
    return
  }

  showDeleteDialog(user)
}

/**
 * クリアボタンクリックイベントを処理します。
 */
const onClearButtonClick = (): void => {
  clearUserForm()
}

/**
 * 一覧の編集ボタンクリックイベントを処理します。
 *
 * @param user ユーザー
 */
const onEditButtonClick = (user: User): void => {
  selectedUserKey.value = user.key

  userForm.value = {
    id: user.id,
    password: '',
    name: user.name,
    nameKana: user.nameKana,
    email: user.email,
    comments: user.comments,
    activeStatus: user.activeStatus,
    createUserKey: user.createUserKey,
  }

  window.scrollTo({
    top: 0,
    behavior: 'smooth',
  })
}

/**
 * 一覧の削除ボタンクリックイベントを処理します。
 *
 * @param user ユーザー
 */
const onTableDeleteButtonClick = (user: User): void => {
  showDeleteDialog(user)
}

/**
 * 削除確認ボタンクリックイベントを処理します。
 */
const onDeleteConfirmButtonClick = async (): Promise<void> => {
  if (deleteTargetUser.value === null) {
    return
  }

  try {
    isProcessing.value = true

    await remove(deleteTargetUser.value.key)
    await loadUsers()

    clearUserForm()
    closeDeleteDialog()
    showMessage('ユーザーを削除しました。', 'success')
  } catch (error) {
    console.error(error)
    showMessage('ユーザーの削除に失敗しました。', 'error')
  } finally {
    isProcessing.value = false
  }
}

/**
 * 削除キャンセルボタンクリックイベントを処理します。
 */
const onDeleteCancelButtonClick = (): void => {
  closeDeleteDialog()
}

// *****************************************************************************
// 関数
// *****************************************************************************

/**
 * ユーザー一覧を取得します。
 */
const loadUsers = async (): Promise<void> => {
  try {
    isLoading.value = true

    users.value = await findAll()
  } catch (error) {
    console.error(error)
    showMessage('ユーザー一覧の取得に失敗しました。', 'error')
  } finally {
    isLoading.value = false
  }
}

/**
 * ユーザー入力情報の初期値を生成します。
 *
 * @returns ユーザー入力情報
 */
function createInitialUserForm(): CreateUserRequest {
  return {
    id: '',
    password: '',
    name: '',
    nameKana: '',
    email: '',
    comments: '',
    activeStatus: 1,
    createUserKey: 1,
  }
}

/**
 * ユーザー入力情報を初期化します。
 */
const clearUserForm = (): void => {
  selectedUserKey.value = null
  userForm.value = createInitialUserForm()
  isPasswordVisible.value = false
}

/**
 * 削除確認ダイアログを表示します。
 *
 * @param user 削除対象ユーザー
 */
const showDeleteDialog = (user: User): void => {
  deleteTargetUser.value = user
  isDeleteDialogVisible.value = true
}

/**
 * 削除確認ダイアログを閉じます。
 */
const closeDeleteDialog = (): void => {
  deleteTargetUser.value = null
  isDeleteDialogVisible.value = false
}

/**
 * メッセージを表示します。
 *
 * @param text メッセージ
 * @param color メッセージ色
 */
const showMessage = (text: string, color: string): void => {
  message.value = text
  messageColor.value = color
  isMessageVisible.value = true
}
</script>

<!-- ####################################################################### -->
<!-- style                                                                   -->
<!-- ####################################################################### -->
<style lang="scss" scoped></style>
