/** The editor would change what only raw Markdown can hold: a page header, or a picture from another website. */
export const needsMarkdown = (text: string) => /^---\r?\n|!\[[^\]]*\]\((?!file:)/.test(text)
