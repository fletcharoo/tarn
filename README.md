# tarn

Tarn is a simple, expression-based language inspired by Elixir. It was designed out of the desire for a readable expression-based language with modern features that can be embedded, interpreted, and compiled. Although it is a pet project, it is intended to be sophisticated enough to build usable software.

Language Design Guidelines:
1. **Everything is an expression:** All blocks resolve to a value equal to its last expression.
2. **Blazingly readable:** The syntax of this language is kept minimal while using full-word keywords where reasonable to describe what's happening
3. **Code as literal data:** All code is considered data and evaluated at runtime. However, builtins that accept code (like `match`) require literal blocks, so the compiler, LSP, and debugger can always see the whole program. This also eliminates DSLs maintaining the simplicity of the language.
4. **One obvious way:** There should only ever be one way to express functionality, except for explicitly chosen exceptions.
5. **Explicit over implicit:** No hidden functionality, no implicit conversions, no silent failures. What you see is what you get.
6. **Errors as values:** Functions that could error return a union type of its return values or an error. This possible error **must** be handled or the program will fail to run or compile.
7. **Data flows left to right:** Pipes pass the value as the first argument, thus the subject of a function should always be the first argument. This allows code to be written in the order of how it executes.
8. **Small core, large libraries:** The language only has the bare minimum builtin functionality, the rest lives in libraries written in the language itself.
9. **One program, multiple backends, same functionality:** Whether the program is being embedded, interpreted, or compiled, it should execute the same and provide the exact same output. This allows for rapid development with an interpreter, and fast performance when compiled.

Buildin Rules:
For a function to be considered a builtin it must match ALL of the following conditions:
1. Tarn code can't express it (it needs runtime internals)
2. It has to work on any type (Tarn has no generics)
3. It has to give byte-identical results on every backend (interpreted, compiled, embedded)
