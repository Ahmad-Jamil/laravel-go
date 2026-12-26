import { defineConfig, devices } from '@playwright/test';

const port = process.env.E2E_PORT ?? '8765';

// The app must be built first (`npm run build`), because the server serves public/build.
export default defineConfig({
    testDir: './e2e',
    // The tests share one seeded database, so they run one after another.
    fullyParallel: false,
    workers: 1,
    retries: process.env.CI ? 1 : 0,
    reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
    use: {
        baseURL: `http://127.0.0.1:${port}`,
        trace: 'retain-on-failure',
    },
    projects: [
        { name: 'setup', testMatch: /auth\.setup\.ts/ },
        {
            name: 'chromium',
            testIgnore: /auth\.setup\.ts/,
            dependencies: ['setup'],
            use: { ...devices['Desktop Chrome'] },
        },
    ],
    webServer: {
        command: 'node e2e/serve.mjs',
        url: `http://127.0.0.1:${port}/`,
        timeout: 180_000,
        reuseExistingServer: false,
        stdout: 'pipe',
        stderr: 'pipe',
    },
});
