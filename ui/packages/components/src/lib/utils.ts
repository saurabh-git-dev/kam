import { createCn } from "cn/engine"
import tables from "./cnTables"

// Merge tables compiled from cn.config.mjs, with kam's own class groups. Compiled ahead, since cn/config would bring
// the whole compiler into the first screen.
export const cn = createCn(tables)
