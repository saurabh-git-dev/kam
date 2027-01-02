// kam's own scales from styles.css, so that cn knows h-ctl and h-9 set the same thing and the later one wins.
// After a change here run `pnpm --filter @kam/ui cn-tables`; tests/cnTables.test.mjs checks that the tables match.
export default {
    extend: {
        theme: {
            spacing: ["row", "ctl", "ctl-sm", "ctl-lg", "pad", "dialog-max"],
            shadow: ["raised", "float"],
            container: ["dialog-sm", "dialog-md", "dialog-lg"],
        },
    },
}
