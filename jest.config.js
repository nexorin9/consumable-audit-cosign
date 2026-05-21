module.exports = {
  testMatch: [
    '**/*_test.ts',
    '**/*_spec.ts',
  ],
  testPathIgnorePatterns: [
    // Ignore only node_modules directory itself, not parent directories containing "node_modules"
    '/node_modules/',
    '/dist/',
    '/build/',
  ],
  moduleFileExtensions: ['ts', 'tsx', 'js', 'jsx', 'json'],
  transform: {
    '^.+\\.ts$': ['ts-jest', { tsconfig: 'tsconfig.json' }],
  },
};
