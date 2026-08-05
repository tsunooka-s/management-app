// *****************************************************************************
// 説明 : ユーザー情報
// -----------------------------------------------------------------------------
// ユーザー情報を保持する型です。
// *****************************************************************************

export interface User {

  /** キー */
  key: number

  /** ユーザーID */
  id: string

  /** ユーザー名 */
  name: string

  /** ユーザー名(カナ) */
  nameKana: string

  /** メールアドレス */
  email: string

  /** コメント */
  comments: string

  /** 有効状態 */
  activeStatus: number

  /** 作成日時 */
  createDateTime: string

  /** 作成者キー */
  createUserKey: number

  /** 更新日時 */
  updateDateTime: string

  /** 更新者キー */
  updateUserKey: number
}