import DefaultTheme from 'vitepress/theme'
import FgoPlayground from './components/FgoPlayground.vue'
import Layout from './Layout.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  Layout,
  enhanceApp({ app }) {
    app.component('FgoPlayground', FgoPlayground)
  },
}
