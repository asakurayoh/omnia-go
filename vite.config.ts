import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

// In DDEV, the HTTPS router serves Vite.
const ddevUrl = process.env.DDEV_PRIMARY_URL;
// Another device can't reach the DDEV address: it needs its own (see docs/remote-access.md).
const remoteUrl = process.env.REMOTE_URL && new URL(process.env.REMOTE_URL).origin;
// The pages of the spaces load their scripts from there too. DDEV lists their hosts, with * for the subdomains.
const ddevPort = ddevUrl && new URL(ddevUrl).port;
const origins = [
    remoteUrl || [],
    (process.env.DDEV_HOSTNAME ?? '').split(',').map((hostname) => {
        const origin = `https://${hostname}${ddevPort ? `:${ddevPort}` : ''}`;
        const pattern = origin.replaceAll('.', '\\.').replace('*', '[a-z0-9-]+');

        return hostname.startsWith('*.') ? new RegExp(`^${pattern}$`) : origin;
    }),
].flat();

export default defineConfig(({ isSsrBuild }) => ({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['.ddev/**', '.claude/**', 'skills-lock.json', '**/*.md', 'resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    ssr: isSsrBuild ? { noExternal: true } : undefined,
    server: {
        ...(ddevUrl
            ? {
                  host: '0.0.0.0',
                  port: 5173,
                  strictPort: true,
                  origin: `${remoteUrl || ddevUrl}:5173`,
                  cors: { origin: origins },
                  allowedHosts: remoteUrl ? ['.ddev.site', new URL(remoteUrl).hostname] : ['.ddev.site'],
              }
            : { host: 'localhost' }),
        watch: { ignored: ['**/storage/**'] },
    },
}));
