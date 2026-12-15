const vscode = require("vscode");
const cp = require("child_process");
const os = require("os");

const TOKEN_TYPES = [
  "keyword",
  "string",
  "number",
  "comment",
  "operator",
  "function",
  "variable",
  "type",
  "enumMember",
  "parameter",
  "property",
  "namespace",
];

let client;
let diagnostics;
let output;

function activate(context) {
  diagnostics = vscode.languages.createDiagnosticCollection("tarn");
  output = vscode.window.createOutputChannel("Tarn LSP");
  client = new LSPClient(diagnostics, output);
  context.subscriptions.push(diagnostics, output, client);

  context.subscriptions.push(
    vscode.languages.registerDefinitionProvider({ language: "tarn" }, {
      async provideDefinition(document, position) {
        const result = await client.request("textDocument/definition", {
          textDocument: { uri: document.uri.toString() },
          position: { line: position.line, character: position.character },
        });
        return toDefinition(result);
      },
    })
  );

  const legend = new vscode.SemanticTokensLegend(TOKEN_TYPES, []);
  context.subscriptions.push(
    vscode.languages.registerDocumentSemanticTokensProvider({ language: "tarn" }, {
      async provideDocumentSemanticTokens(document) {
        const result = await client.request("textDocument/semanticTokens/full", {
          textDocument: { uri: document.uri.toString() },
        });
        const data = result && Array.isArray(result.data) ? result.data : [];
        return new vscode.SemanticTokens(new Uint32Array(data));
      },
    }, legend)
  );

  context.subscriptions.push(
    vscode.workspace.onDidOpenTextDocument((document) => client.open(document)),
    vscode.workspace.onDidChangeTextDocument((event) => client.change(event.document)),
    vscode.workspace.onDidCloseTextDocument((document) => client.close(document)),
  );

  client.start();
}

function deactivate() {
  if (client) {
    client.dispose();
  }
}

function toRange(range) {
  return new vscode.Range(
    range.start.line,
    range.start.character,
    range.end.line,
    range.end.character,
  );
}

function toDefinition(result) {
  if (!result) {
    return undefined;
  }
  const locations = Array.isArray(result) ? result : [result];
  return locations.map(
    (location) => new vscode.Location(vscode.Uri.parse(location.uri), toRange(location.range))
  );
}

function severity(value) {
  switch (value) {
    case 1:
      return vscode.DiagnosticSeverity.Error;
    case 2:
      return vscode.DiagnosticSeverity.Warning;
    case 3:
      return vscode.DiagnosticSeverity.Information;
    default:
      return vscode.DiagnosticSeverity.Hint;
  }
}

class LSPClient {
  constructor(diagnosticCollection, outputChannel) {
    this.diagnostics = diagnosticCollection;
    this.output = outputChannel;
    this.nextID = 1;
    this.pending = new Map();
    this.buffer = Buffer.alloc(0);
    this.opened = new Set();
    this.process = null;
    this.ready = Promise.resolve();
  }

  start() {
    let serverPath = vscode.workspace.getConfiguration("tarn").get("server.path") || "tarn-lsp";
    if (serverPath.startsWith("~/")) {
      serverPath = os.homedir() + serverPath.slice(1);
    }

    this.process = cp.spawn(serverPath, [], { stdio: ["pipe", "pipe", "pipe"] });
    this.process.stdout.on("data", (chunk) => this.onData(chunk));
    this.process.stderr.on("data", (chunk) => this.output.append(chunk.toString()));
    this.process.on("error", (err) => {
      vscode.window.showErrorMessage(`Tarn LSP failed to start (${serverPath}): ${err.message}`);
    });
    this.process.on("exit", (code, signal) => {
      for (const { reject } of this.pending.values()) {
        reject(new Error(`tarn-lsp exited (${code || signal})`));
      }
      this.pending.clear();
      this.opened.clear();
    });

    const workspaceFolder = vscode.workspace.workspaceFolders?.[0];
    this.ready = this.request("initialize", {
      processId: process.pid,
      rootUri: workspaceFolder ? workspaceFolder.uri.toString() : null,
      capabilities: {
        textDocument: {
          synchronization: { dynamicRegistration: false },
          definition: { dynamicRegistration: false },
          semanticTokens: {
            dynamicRegistration: false,
            requests: { full: true },
            tokenTypes: TOKEN_TYPES,
            tokenModifiers: [],
            formats: ["relative"],
          },
        },
      },
    }).then(() => {
      this.notify("initialized", {});
      for (const document of vscode.workspace.textDocuments) {
        this.open(document);
      }
    }).catch((err) => {
      this.output.appendLine(`initialize failed: ${err.message}`);
    });
  }

  open(document) {
    if (document.languageId !== "tarn") {
      return;
    }
    this.ready.then(() => {
      const uri = document.uri.toString();
      if (this.opened.has(uri)) {
        return;
      }
      this.opened.add(uri);
      this.notify("textDocument/didOpen", {
        textDocument: {
          uri,
          languageId: document.languageId,
          version: document.version,
          text: document.getText(),
        },
      });
    });
  }

  change(document) {
    if (document.languageId !== "tarn") {
      return;
    }
    this.ready.then(() => {
      const uri = document.uri.toString();
      if (!this.opened.has(uri)) {
        this.open(document);
        return;
      }
      this.notify("textDocument/didChange", {
        textDocument: { uri, version: document.version },
        contentChanges: [{ text: document.getText() }],
      });
    });
  }

  close(document) {
    if (document.languageId !== "tarn") {
      return;
    }
    this.ready.then(() => {
      const uri = document.uri.toString();
      if (!this.opened.has(uri)) {
        return;
      }
      this.opened.delete(uri);
      this.notify("textDocument/didClose", {
        textDocument: { uri },
      });
      this.diagnostics.delete(document.uri);
    });
  }

  request(method, params) {
    const id = this.nextID++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      try {
        this.send({ jsonrpc: "2.0", id, method, params });
      } catch (err) {
        this.pending.delete(id);
        reject(err);
      }
    });
  }

  notify(method, params) {
    try {
      this.send({ jsonrpc: "2.0", method, params });
    } catch (err) {
      this.output.appendLine(`failed to send ${method}: ${err.message}`);
    }
  }

  send(message) {
    if (!this.process || !this.process.stdin.writable) {
      throw new Error("tarn-lsp is not running");
    }
    const body = Buffer.from(JSON.stringify(message), "utf8");
    const header = Buffer.from(`Content-Length: ${body.length}\r\n\r\n`, "utf8");
    this.process.stdin.write(Buffer.concat([header, body]));
  }

  onData(chunk) {
    this.buffer = Buffer.concat([this.buffer, chunk]);
    while (true) {
      const headerEnd = this.buffer.indexOf("\r\n\r\n");
      if (headerEnd === -1) {
        return;
      }
      const header = this.buffer.slice(0, headerEnd).toString("utf8");
      const match = /Content-Length:\s*(\d+)/i.exec(header);
      if (!match) {
        this.buffer = this.buffer.slice(headerEnd + 4);
        continue;
      }
      const length = parseInt(match[1], 10);
      const total = headerEnd + 4 + length;
      if (this.buffer.length < total) {
        return;
      }
      const body = this.buffer.slice(headerEnd + 4, total).toString("utf8");
      this.buffer = this.buffer.slice(total);
      let message;
      try {
        message = JSON.parse(body);
      } catch (err) {
        this.output.appendLine(`invalid message: ${err.message}`);
        continue;
      }
      this.handleMessage(message);
    }
  }

  handleMessage(message) {
    if (message.method === "textDocument/publishDiagnostics") {
      this.publishDiagnostics(message.params);
      return;
    }
    if (message.method !== undefined) {
      if (message.id !== undefined) {
        this.notify("$/cancelRequest", { id: message.id });
      }
      return;
    }
    const pending = this.pending.get(message.id);
    if (!pending) {
      return;
    }
    this.pending.delete(message.id);
    if (message.error) {
      pending.reject(new Error(message.error.message || "LSP error"));
    } else {
      pending.resolve(message.result);
    }
  }

  publishDiagnostics(params) {
    const uri = vscode.Uri.parse(params.uri);
    const items = (params.diagnostics || []).map((item) => {
      const diagnostic = new vscode.Diagnostic(
        toRange(item.range),
        item.message,
        severity(item.severity),
      );
      if (item.source) {
        diagnostic.source = item.source;
      }
      return diagnostic;
    });
    this.diagnostics.set(uri, items);
  }

  dispose() {
    if (this.process) {
      this.process.kill();
      this.process = null;
    }
  }
}

module.exports = { activate, deactivate };
