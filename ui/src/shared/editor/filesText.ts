/** Text that kam wrote for a comment with only files. It is written again when the files change. */
export const withoutFilesText = (body: string) => (/^Attached \d+ files?\.$/.test(body) ? "" : body)
