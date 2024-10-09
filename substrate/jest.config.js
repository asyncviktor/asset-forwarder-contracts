/** @type {import('ts-jest').JestConfigWithTsJest} */
module.exports = {
  preset: "ts-jest",
  runTestsByPath: true,
  // testEnvironment: 'node',
  // testTimeout: 20000,
  globalSetup: "./tests/global/globalSetup.ts",
  injectGlobals: true,
  globalTeardown: "./tests/global/globalTeardown.ts",
};
