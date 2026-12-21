import { expect, it } from "vitest"
import { itemPath, type Notice } from "./noticeText"

const notice = (field: string) =>
    ({ projectKey: "ATL", number: 7, activityId: 12, field }) as Notice

it("leads a comment to itself, and any other change to its item", () => {
    expect(itemPath(notice("comment"))).toBe("/projects/ATL?item=ATL-7&tab=comments#comment-12")
    expect(itemPath(notice("state"))).toBe("/projects/ATL?item=ATL-7")
})
