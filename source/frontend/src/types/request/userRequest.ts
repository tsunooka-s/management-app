// *****************************************************************************
// 説明 : ユーザーリクエストの型定義
// *****************************************************************************

/**
 * ユーザー登録リクエストです。
 */
export interface CreateUserRequest {
  id: string
  password: string
  name: string
  nameKana: string
  email: string
  comments: string
  activeStatus: number
  createUserKey: number
}

/**
 * ユーザー更新リクエストです。
 */
export interface UpdateUserRequest {
  password: string
  name: string
  nameKana: string
  email: string
  comments: string
  activeStatus: number
  updateUserKey: number
}
