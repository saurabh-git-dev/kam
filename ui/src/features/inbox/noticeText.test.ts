import { expect, it } from "vitest"
import { describe, groupPath, itemPath, type Notice } from "./noticeText"

const notice = (field: string) =>
    ({ projectKey: "ATL", number: 7, activityId: 12, commentId: 12, field }) as Notice

it("leads a comment to itself, and any other change to its item", () => {
    expect(itemPath(notice("comment"))).toBe("/projects/ATL?item=ATL-7&tab=comments#comment-12")
    expect(itemPath(notice("state"))).toBe("/projects/ATL?item=ATL-7")
})

it("leads an entry of several unread comments to the comments, which open at the first unread one", () => {
    const comment = (activityId: number, seen: boolean) => ({
        ...notice("comment"),
        activityId,
        commentId: activityId,
        seen,
    })
    const item = "/projects/ATL?item=ATL-7"
    expect(groupPath([comment(15, false), notice("state"), comment(13, false)])).toBe(
        item + "&tab=comments",
    )
    expect(groupPath([comment(15, false), comment(13, true)])).toBe(
        item + "&tab=comments#comment-15",
    )
    expect(groupPath([notice("state"), comment(15, false), comment(13, false)])).toBe(item)
})

it("leads an edit that mentions the person to the comment it changed", () => {
    const edit = { ...notice("comment"), activityId: 40, commentId: 12 }
    expect(itemPath(edit)).toBe("/projects/ATL?item=ATL-7&tab=comments#comment-12")
})

it("tells a reaction to the person's comment with the comment, and leads to it", () => {
    const reaction = {
        ...notice("reaction"),
        activityId: 41,
        commentId: 12,
        reaction: "👍",
        actorName: "Ben",
        newValue: "Ship **it**",
    }
    expect(itemPath(reaction)).toBe("/projects/ATL?item=ATL-7&tab=comments#comment-12")
    expect(describe(reaction)).toEqual({ action: "reacted 👍 to your comment", excerpt: "Ship it" })
})
