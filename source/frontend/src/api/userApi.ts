// *****************************************************************************
// 説明 : ユーザーAPI
// -----------------------------------------------------------------------------
// ユーザー情報の取得・登録・更新・削除を行います。
// *****************************************************************************

// *****************************************************************************
// インポート
// *****************************************************************************

import apiClient from '@/plugins/axios'

import type { CreateUserRequest, UpdateUserRequest } from '@/types/request/userRequest'
import type { User } from '@/types/user'

// *****************************************************************************
// 型
// *****************************************************************************

/**
 * APIから返却されるユーザー情報です。
 */
interface UserApiResponse {
  key: number
  id: string
  name: string
  name_kana: string | null
  email: string
  comments: string | null
  active_status: number
  create_date_time: string
  create_user_key: number | null
  update_date_time: string
  update_user_key: number | null
}

// *****************************************************************************
// 関数
// *****************************************************************************

/**
 * ユーザー一覧を取得します。
 *
 * @returns ユーザー一覧
 */
export const findAll = async (): Promise<User[]> => {
  const response = await apiClient.get<UserApiResponse[]>('/users')

  return response.data.map(toUser)
}

/**
 * ユーザーを取得します。
 *
 * @param key ユーザーキー
 *
 * @returns ユーザー
 */
export const findByKey = async (key: number): Promise<User> => {
  const response = await apiClient.get<UserApiResponse>(`/users/${key}`)

  return toUser(response.data)
}

/**
 * ユーザーを登録します。
 *
 * @param request ユーザー登録リクエスト
 *
 * @returns 登録したユーザー
 */
export const create = async (request: CreateUserRequest): Promise<User> => {
  const response = await apiClient.post<UserApiResponse>('/users', {
    id: request.id,
    password: request.password,
    name: request.name,
    name_kana: request.nameKana,
    email: request.email,
    comments: request.comments,
    active_status: request.activeStatus,
    create_user_key: request.createUserKey,
  })

  return toUser(response.data)
}

/**
 * ユーザーを更新します。
 *
 * @param key ユーザーキー
 * @param request ユーザー更新リクエスト
 *
 * @returns 更新したユーザー
 */
export const update = async (key: number, request: UpdateUserRequest): Promise<User> => {
  const response = await apiClient.put<UserApiResponse>(`/users/${key}`, {
    password: request.password,
    name: request.name,
    name_kana: request.nameKana,
    email: request.email,
    comments: request.comments,
    active_status: request.activeStatus,
    update_user_key: request.updateUserKey,
  })

  return toUser(response.data)
}

/**
 * ユーザーを削除します。
 *
 * @param key ユーザーキー
 */
export const remove = async (key: number): Promise<void> => {
  await apiClient.delete(`/users/${key}`)
}

/**
 * APIレスポンスを画面用のユーザー情報へ変換します。
 *
 * @param response APIレスポンス
 *
 * @returns ユーザー情報
 */
const toUser = (response: UserApiResponse): User => {
  return {
    key: response.key,
    id: response.id,
    name: response.name,
    nameKana: response.name_kana ?? '',
    email: response.email,
    comments: response.comments ?? '',
    activeStatus: response.active_status,
    createDateTime: response.create_date_time,
    createUserKey: response.create_user_key ?? 0,
    updateDateTime: response.update_date_time,
    updateUserKey: response.update_user_key ?? 0,
  }
}
