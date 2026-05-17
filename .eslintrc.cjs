module.exports = {
  root: true,
  env: { browser: true, es2020: true, node: true },
  extends: [
    'eslint:recommended',
    'plugin:@typescript-eslint/recommended',
    'plugin:react-hooks/recommended'
  ],
  ignorePatterns: ['out', 'dist', 'node_modules', '*.js'],
  parser: '@typescript-eslint/parser',
  plugins: ['react-refresh'],
  rules: {
    'react-refresh/only-export-components': [
      'warn',
      { allowConstantExport: true }
    ],
    '@typescript-eslint/no-explicit-any': 'warn',
    '@typescript-eslint/no-unused-vars': ['error', { argsIgnorePattern: '^_' }],
    'no-restricted-globals': [
      'error',
      {
        name: 'require',
        message: 'Use ES modules instead of require()'
      }
    ]
  },
  overrides: [
    {
      files: ['src/renderer/**/*'],
      rules: {
        'no-restricted-globals': [
          'error',
          {
            name: 'require',
            message: 'Never use require() in renderer. Use window.electron API instead.'
          },
          {
            name: 'process',
            message: 'Never access process in renderer. Use window.electron API instead.'
          }
        ]
      }
    }
  ]
}
