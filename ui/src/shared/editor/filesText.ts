/** Text that kam wrote for a comment with only files. It is written again when the files change. */
export const withoutFilesText = (body: string) => (/^Attached \d+ files?\.$/.test(body) ? "" : body)

/** The same text, for a comment that is not sent yet. */
export const filesText = (files: number) => `Attached ${files} file${files === 1 ? "" : "s"}.`

/** The files a text shows, as links to file:<id>. */
export const filesShown = (text: string) => [
    ...new Set(Array.from(text.matchAll(/\]\(file:([0-9a-f-]{36})\)/g), (m) => m[1])),
]
