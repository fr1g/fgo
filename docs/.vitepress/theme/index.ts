import DefaultTheme from 'vitepress/theme'
import FgoPlayground from './components/FgoPlayground.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  enhanceApp({ app }) {
    app.component('FgoPlayground', FgoPlayground)
  },
}
