// *****************************************************************************
// 説明 : Vuetify設定
// -----------------------------------------------------------------------------
// Vuetifyのテーマ・コンポーネント・ディレクティブを設定します。
// *****************************************************************************

// *****************************************************************************
// インポート
// *****************************************************************************
// Material Design Icons
import '@mdi/font/css/materialdesignicons.css'

// Vuetify
import 'vuetify/styles'
import { createVuetify, type ThemeDefinition } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

// *****************************************************************************
// テーマ
// *****************************************************************************

// デフォルトテーマ
const defaultTheme: ThemeDefinition = {
  dark: false,
  colors: {
    background: '#fbfbfb',
    primary: '#f5e509',
    secondary: '#ebe8e8',
    accent: '#f9f9f9',

    success: '#2a8138',
    info: '#03A9F4',
    warning: '#a6f1f7',
    error: '#f51e1e',
  },
}

// *****************************************************************************
// Vuetify生成
// *****************************************************************************

const vuetify = createVuetify({
  theme: {
    defaultTheme: 'defaultTheme',
    themes: {
      defaultTheme,
    },
    variations: {
      colors: [
        'background',
        'primary',
        'secondary',
        'accent',
        'success',
        'info',
        'warning',
        'error',
      ],
      lighten: 5,
      darken: 4,
    },
  },

  components,
  directives,
})

// *****************************************************************************
// エクスポート
// *****************************************************************************

export default vuetify