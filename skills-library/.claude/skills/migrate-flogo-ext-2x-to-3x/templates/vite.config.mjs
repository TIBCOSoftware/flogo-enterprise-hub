import { defineConfig } from 'vite';
import { fileURLToPath } from 'node:url';
import { dirname, resolve } from 'node:path';
import { glob } from 'glob';
import { error } from 'node:console';
import checker from 'vite-plugin-checker';

// --- Main Configuration ---
// Adjust these settings to control the build process.
const config = {
  // List of source directories to scan for entry points.
  sourcePaths: ['src/app/{{CATEGORY}}'],

  // Libraries to exclude from the bundle. Only exact rxjs entry points are external,
  // so any other rxjs/* import still reaches enforceRxjsImportsPlugin and fails the build.
  externalLibs: [/^@tibcosoftware\//, /^rxjs$/, /^rxjs\/operators$/],

};

// --- Vite Configuration ---
const rootDir = dirname(fileURLToPath(import.meta.url));

export default defineConfig(({ mode }) => ({
  plugins: [
    checker({
      typescript: true,
      enableBuild: true,
    }),
    enforceLodashImportsPlugin(), 
    enforceRxjsImportsPlugin()
  ],
  build: {
    lib: {
      entry: discoverEntries(config.sourcePaths, rootDir),
      formats: ['es'],
      fileName: (_format, entryName) => `${entryName}.js`,
    },
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: mode !== 'production',
    minify: mode === 'production',
    rollupOptions: {
      external: config.externalLibs,
    },
  },
}));

// --- Helper Functions & Plugins ---
function discoverEntries(sourcePaths, root) {
  return Object.fromEntries(
    sourcePaths.flatMap(srcPath => {
      const normalizedSrcPath = srcPath.replace(/\\/g, '/');
      return glob.sync(`${normalizedSrcPath}/**/*.ts`).map(file => {
        const normalizedFile = file.replace(/\\/g, '/');
        const entryName = normalizedFile.replace(`${normalizedSrcPath}/`, '').replace('.ts', '');
        return [entryName, resolve(root, file)];
      });
    })
  );
}

function enforceLodashImportsPlugin() {
  const namespaceImportRegex = /import\s+\*\s+as\s+\w+\s+from\s+['"]lodash-es['"]/;
  return {
    name: 'enforce-lodash-es-imports',
    enforce: 'pre',
    resolveId(source, importer) {
      if (source === 'lodash' || source.startsWith('lodash/')) {
        const fileInfo = importer ? `\n  File: ${importer}` : '';
        throw new Error(
          `\n❌ Forbidden lodash import detected!${fileInfo}\n  Import: "${source}"\n\n` +
          `✅ Solution:\n` +
          `  - Replace "${source}" with "lodash-es"\n` +
          `  - Example: import { assign, map } from 'lodash-es';\n\n` +
          `📖 Why? lodash-es provides proper ESM support for tree-shaking.`
        );
      }
      return null;
    },
    transform(code, id) {
      if ((id.endsWith('.ts') || id.endsWith('.js')) && namespaceImportRegex.test(code)) {
        const match = code.match(namespaceImportRegex);
        const lineNumber = code.substring(0, match.index).split('\n').length;
        throw new Error(
          `\n❌ Forbidden namespace import from 'lodash-es' detected!\n` +
          `  File: ${id}\n` +
          `  Line: ~${lineNumber}\n` +
          `  Found: ${match[0]}\n\n` +
          `✅ Solution:\n` +
          `  - Use named imports instead of namespace imports\n` +
          `  - Replace with: import { functionName } from 'lodash-es';\n` +
          `  - Example: import { assign, map, filter } from 'lodash-es';\n\n` +
          `📖 Why? Named imports enable better tree-shaking and reduce bundle size.`
        );
      }
      return null;
    },
  };
}

function enforceRxjsImportsPlugin() {
  return {
    name: 'enforce-rxjs-imports',
    enforce: 'pre',
    resolveId(source, importer) {
      if (source.startsWith('rxjs/') && source !== 'rxjs/operators') {
        const fileInfo = importer ? `\n  File: ${importer}` : '';
        const moduleName = source.replace('rxjs/', '');
        throw new Error(
          `\n❌ Forbidden RxJS subpath import detected!${fileInfo}\n  Import: "${source}"\n\n` +
          `✅ Solution:\n` +
          `  - Replace "${source}" with "rxjs"\n` +
          `  - Import from root: import { ${moduleName} } from 'rxjs';\n` +
          `  - Or: import { map, filter } from 'rxjs/operators';\n\n` +
          `📖 Why? RxJS v6+ uses a flat structure. Only 'rxjs' and 'rxjs/operators' are allowed.`
        );
      }
      return null;
    },
  };
}
