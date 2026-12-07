import { Editor, loader } from "@monaco-editor/react";
import * as monaco from "monaco-editor";
import EditorWorker from "monaco-editor/editor/editor.worker?worker";
import JsonWorker from "monaco-editor/language/json/json.worker?worker";

// Vite inlines Monaco's default editor worker as a data: URL whose relative imports fail to load, so every worker is supplied here.
self.MonacoEnvironment = {
  getWorker: (_, label) => (label === "json" ? new JsonWorker() : new EditorWorker()),
};

// Without this the loader fetches Monaco from jsDelivr, which air-gapped clusters cannot reach.
loader.config({ monaco });

export { Editor };
