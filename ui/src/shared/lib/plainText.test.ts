import { describe, expect, it } from "vitest"
import { plainText } from "./plainText"

describe("plainText", () => {
    it("shows what was typed, not the editor's escapes", () => {
        expect(plainText("&amp;\\_&lt;;^/\\_^:%%")).toBe("&_<;^/_^:%%")
        expect(plainText("a \\*b\\* &#39;c&#39; &gt; d")).toBe("a *b* 'c' > d")
    })
    it("drops markdown's marks and links", () => {
        expect(plainText("# Title\n- **bold** [link](https://x)")).toBe("Title bold link")
    })
})
