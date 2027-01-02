import { act, renderHook } from "@testing-library/react"
import { afterEach, describe, expect, it } from "vitest"
import { filterInAddress } from "./feedFilters"
import { useItemPanelLayout } from "./hooks/useItemPanelLayout"

const at = (search: string) => history.replaceState(null, "", "/projects/ATL" + search)

describe("the item feed's filter in the address", () => {
    afterEach(() => at(""))

    it("opens the filter a link names, an earlier tab's nearest, and Activity for none", () => {
        at("?item=ATL-1&tab=comments")
        expect(filterInAddress()).toBe("Comments")
        at("?item=ATL-1&tab=activities")
        expect(filterInAddress()).toBe("All")
        at("?item=ATL-1&tab=nothing")
        expect(filterInAddress()).toBe("Activity")
        at("?item=ATL-1")
        expect(filterInAddress()).toBe("Activity")
    })

    it("writes the filter back when another one is chosen, without a step to go back through", () => {
        at("?item=ATL-1&tab=comments")
        const steps = history.length
        const { result } = renderHook(() => useItemPanelLayout())
        act(() => result.current.setFilter("Code"))
        expect(location.search).toBe("?item=ATL-1&tab=code")
        expect(history.length).toBe(steps)
    })
})
