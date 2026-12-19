import { readFile } from "node:fs/promises"
import { PGlite } from "@electric-sql/pglite"
const t = performance.now()
const db = await PGlite.create({ loadDataDir: new Blob([await readFile(process.argv[2])]) })
console.log(Math.round(performance.now() - t), "ms", (await db.query("select count(*) n from work_items")).rows, (await db.query("select title from wiki_pages")).rows.length)
