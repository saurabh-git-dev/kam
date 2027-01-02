import type { MarkdownToken, MarkdownTokenizer } from "@tiptap/core"
import {
    Marked,
    type Lexer,
    type MarkedExtension,
    type TokenizerExtension,
    type Tokens,
} from "marked"
import { calloutSyntax, foldSyntax, formulaBlockSyntax } from "../syntax/blocks"
import { formulaSyntax, itemReferenceSyntax, mentionSyntax, textFileSyntax } from "../syntax/inline"
import { orderedListTokenizer } from "./orderedLists"
import { tableTokenizer, taskListTokenizer, type TokenizerLexer } from "./taskLists"

// The editor's Markdown dialect, on its own marked: the editor's tokenizers, in the order the editor registers them.

const tokenizers: MarkdownTokenizer[] = [
    orderedListTokenizer,
    taskListTokenizer,
    tableTokenizer,
    mentionSyntax.tokenizer,
    itemReferenceSyntax.tokenizer,
    textFileSyntax.tokenizer,
    formulaSyntax.tokenizer,
    formulaBlockSyntax.tokenizer,
    calloutSyntax.tokenizer,
    foldSyntax.tokenizer,
]

export const marked = new Marked({ gfm: true, breaks: true })
// Keep authored HTML literal. Only render nodes and attributes from our schema.
marked.use({ tokenizer: { html: () => undefined, tag: () => undefined } } as MarkedExtension)

function helpersFor(lexer: Lexer): TokenizerLexer {
    return {
        inlineTokens: (src) => lexer.inlineTokens(src) as MarkdownToken[],
        blockTokens: (src) => {
            const top = lexer.state.top
            try {
                return lexer.blockTokens(src) as MarkdownToken[]
            } finally {
                lexer.state.top = top
            }
        },
        isParagraphContinuation: (line) => {
            const probe = new marked.Lexer({
                ...marked.defaults,
                extensions: undefined,
                tokenizer: undefined,
            })
            const source = "text\n" + line + "\n"
            const token = probe.blockTokens(source)[0]
            if (token?.type !== "paragraph" || token.raw !== source) return false
            const other = new marked.Lexer(marked.defaults)
            other.state.top = lexer.state.top
            const extensions = marked.defaults.extensions
            if (
                extensions?.startBlock?.some(
                    (start) => (start.call({ lexer: other }, line) ?? -1) >= 0,
                )
            )
                return false
            return !extensions?.block?.some((tokenize) =>
                tokenize.call({ lexer: other } as never, line + "\n", []),
            )
        },
    }
}

marked.use({
    extensions: tokenizers.map(
        ({ name, level = "inline", start, tokenize }): TokenizerExtension => ({
            name,
            level,
            start: typeof start === "function" ? start : (src) => src.indexOf(start as string),
            tokenizer(src, tokens) {
                const result = tokenize(src, tokens as MarkdownToken[], helpersFor(this.lexer))
                if (result?.type)
                    return {
                        ...result,
                        type: result.type,
                        raw: result.raw || "",
                        tokens: result.tokens || [],
                    } as Tokens.Generic
            },
            childTokens: [],
        }),
    ),
})
