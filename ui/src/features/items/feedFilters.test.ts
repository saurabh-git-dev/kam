import { act, renderHook } from "@testing-library/react"
import { afterEach, describe, expect, it } from "vitest"
import { tabInAddress } from "./feedFilters"
import { useItemPanelLayout } from "./hooks/useItemPanelLayout"

const at = (search: string) => history.replaceState(null, "", "/projects/ATL" + search)

describe("the item panel's tab in the address", () => {
    afterEach(() => at(""))

    it("opens the filter a link names, an earlier tab's nearest, and Activity for none", () => {
        at("?item=ATL-1&tab=events")
        expect(tabInAddress()).toBe("Events")
        at("?item=ATL-1&tab=all")
        expect(tabInAddress()).toBe("Events")
        at("?item=ATL-1&tab=comments")
        expect(tabInAddress()).toBe("Activity")
        at("?item=ATL-1&tab=nothing")
        expect(tabInAddress()).toBe("Activity")
        at("?item=ATL-1")
        expect(tabInAddress()).toBe("Activity")
        at("?item=ATL-1&tab=description")
        expect(tabInAddress()).toBe("Description")
    })

    it("writes the filter back when another one is chosen, without a step to go back through", () => {
        at("?item=ATL-1&tab=activity")
        const steps = history.length
        const { result } = renderHook(() => useItemPanelLayout())
        act(() => result.current.setFilter("Events"))
        expect(location.search).toBe("?item=ATL-1&tab=events")
        expect(history.length).toBe(steps)
    })

    it("keeps the feed's filter while the description is shown, and opens it to edit on request", () => {
        at("?item=ATL-1&tab=events")
        const { result } = renderHook(() => useItemPanelLayout())
        act(() => result.current.editDescription())
        expect(result.current.tab).toBe("Description")
        expect(result.current.filter).toBe("Events")
        expect(result.current.writing).toBe(1)
        expect(location.search).toBe("?item=ATL-1&tab=description")
    })
})
