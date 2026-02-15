import { ConfigEnv, UserConfigExport, defineConfig, loadEnv } from "vite";

import { resolve } from "path";
import vue from "@vitejs/plugin-vue";

// https://vitejs.dev/config/
export default ({ mode }: ConfigEnv): UserConfigExport => {
    const env = loadEnv(mode, ".");
    return defineConfig({
        plugins: [vue()],
        server: {
            proxy: {
                "/api": {
                    target: env.VITE_PROXY_TARGET || "http://localhost:8080",
                    changeOrigin: true
                },
                "/files": {
                    target: env.VITE_PROXY_TARGET || "http://localhost:8080",
                    changeOrigin: true
                }
            },
            host: env.VITE_HOST || "0.0.0.0",
            port: parseInt(env.VITE_PORT) || 3000
        },
        build: {
            target: "modules",
            outDir: "dist",
            manifest: false,
            minify: "esbuild",
            emptyOutDir: true,
            sourcemap: false,
            cssCodeSplit: false,
            chunkSizeWarningLimit: 2 << 19
        },
        resolve: {
            alias: [
                {
                    find: "@",
                    replacement: resolve(__dirname, "src")
                }
            ]
        }
    });
};
