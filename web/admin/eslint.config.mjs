// @ts-check
import withNuxt from './.nuxt/eslint.config.mjs'

export default withNuxt(
  {
    files: ['app/components/features/**/*.vue'],
    rules: {
      'no-restricted-syntax': [
        'error',
        {
          selector: 'Literal[value=/:(deep|global)\\(/]',
          message: 'Avoid :deep()/:global() in components/features/ — use scoped layout (ADR-016).'
        }
      ]
    }
  }
)
