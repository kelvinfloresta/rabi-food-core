import { defineConfig } from "eslint/config";
import i18next from "eslint-plugin-i18next";
import reactHooks from "eslint-plugin-react-hooks";
import simpleImportSort from "eslint-plugin-simple-import-sort";
import tseslint from "typescript-eslint";

// Only the project's own conventions: no recommended presets, so a failure always points to a rule the
// project chose.
export default defineConfig(
  { ignores: ["build/", ".react-router/", "node_modules/"] },
  {
    files: ["**/*.{ts,tsx}"],
    languageOptions: { parser: tseslint.parser },
    plugins: {
      "@typescript-eslint": tseslint.plugin,
      i18next,
      "react-hooks": reactHooks,
      "simple-import-sort": simpleImportSort,
    },
    rules: {
      "no-restricted-syntax": [
        "error",
        {
          // A ternary that only picks a text or value stays: an early return would duplicate the whole block
          // to change one word.
          selector: "ConditionalExpression:matches([consequent.type=/^JSX/], [alternate.type=/^JSX/])",
          message:
            "No ternaries choosing between JSX blocks: use {condition && <X />} for one optional block, or an early return before the main JSX for two exclusive blocks.",
        },
        {
          selector: "IfStatement[alternate]",
          message: "No else: use an early return; move nested ifs into a helper function with early returns.",
        },
        {
          selector: ":function > .params TSTypeLiteral",
          message: "No inline parameter types: name the type (ProductSheetProps, not Props).",
        },
      ],
      "@typescript-eslint/no-explicit-any": "error",
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "error",
      "i18next/no-literal-string": ["error", { mode: "jsx-text-only" }],
      "simple-import-sort/imports": "error",
      "simple-import-sort/exports": "error",
    },
  },
);
