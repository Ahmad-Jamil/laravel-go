// Prepares the end-to-end database and serves the app against it. Playwright starts this
// (see playwright.config.ts). It only ever touches a database whose name ends in _e2e.
import { spawn, spawnSync } from 'node:child_process';

const port = process.env.E2E_PORT ?? '8765';
const databaseUrl = process.env.E2E_DATABASE_URL ?? 'mysql://root@127.0.0.1:3306/dalil_e2e';

if (!new URL(databaseUrl).pathname.endsWith('_e2e')) {
    console.error(`Refusing to run: ${databaseUrl} is not an _e2e database, and migrate:fresh would wipe it.`);
    process.exit(1);
}

const env = {
    ...process.env,
    DATABASE_URL: databaseUrl,
    APP_ENV: 'local',
    APP_URL: `http://127.0.0.1:${port}`,
    MAIL_MAILER: 'log',
    QUEUE_CONNECTION: 'sync',
    SESSION_DRIVER: 'database',
    CACHE_STORE: 'database',
    LOG_LEVEL: 'warn',
};

function app(...args) {
    const result = spawnSync('go', ['run', '.', '--no-interaction', ...args], { env, stdio: 'inherit' });
    if (result.status !== 0) {
        process.exit(result.status ?? 1);
    }
}

app('migrate:fresh');
for (const seeder of ['countries', 'languages', 'categories']) {
    app('db:seed', seeder, '--force');
}
app('e2e:seed');

const server = spawn('go', ['run', '.', 'serve', '--host', '127.0.0.1', '--port', port], { env, stdio: 'inherit' });

for (const signal of ['SIGINT', 'SIGTERM']) {
    process.on(signal, () => server.kill(signal));
}
server.on('exit', (code) => process.exit(code ?? 0));
