# tarn

Tarn is a simple, expression-based language inspired by Elixir. It was designed out of the desire for a readable expression-based language with modern features that can be embedded, interpreted, and compiled. Although it is a pet project, it is intended to be sophisticated enough to build usable software.

Language Design Guidelines:
1. **Everything is an expression:** All blocks resolve to a value equal to its last expression.
2. **Blazingly readable:** The syntax of this language is kept minimal while using full-word keywords where reasonable to describe what's happening
3. **Code as literal data:** All code is considered data and evaluated at runtime. However, builtins that accept code (like `match`) require literal blocks, so the compiler, LSP, and debugger can always see the whole program. This also eliminates DSLs maintaining the simplicity of the language.
4. **Zero mutability:** All data is immutable with no userland pointers. Changing data requires making a modified copy. This simplifies how data is passed around the program and eliminates race conditions in concurrent applications.
5. **One obvious way:** There should only ever be one way to express functionality, except for explicitly chosen exceptions.
6. **Explicit over implicit:** No hidden functionality, no implicit conversions, no silent failures. What you see is what you get.
7. **Errors as values:** Functions that could error return a union type of its return values or an error. This possible error **must** be handled or the program will fail to run or compile.
8. **Data flows left to right:** Pipes pass the value as the first argument, thus the subject of a function should always be the first argument. This allows code to be written in the order of how it executes.
9. **Small core, large libraries:** The language only has the bare minimum builtin functionality, the rest lives in libraries written in the language itself.
10. **One program, multiple backends, same functionality:** Whether the program is being embedded, interpreted, or compiled, it should execute the same and provide the exact same output. This allows for rapid development with an interpreter, and fast performance when compiled.
