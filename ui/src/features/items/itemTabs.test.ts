import { act, renderHook } from "@testing-library/react"
import { afterEach, describe, expect, it } from "vitest"
import { tabInAddress } from "./itemTabs"
import { useItemPanelLayout } from "./hooks/useItemPanelLayout"

const at = (search: string) => history.replaceState(null, "", "/projects/ATL" + search)

describe("the item panel's tab in the address", () => {
    afterEach(() => at(""))

    it("opens the tab a link names, and the Overview for none or an unknown one", () => {
        at("?item=ATL-1&tab=activities")
        expect(tabInAddress()).toBe("Activities")
        at("?item=ATL-1&tab=nothing")
        expect(tabInAddress()).toBe("Overview")
        at("?item=ATL-1")
        expect(tabInAddress()).toBe("Overview")
    })

    it("writes the tab back when another one is chosen, without a step to go back through", () => {
        at("?item=ATL-1&tab=overview")
        const steps = history.length
        const { result } = renderHook(() => useItemPanelLayout())
        act(() => result.current.setTab("Relations"))
        expect(location.search).toBe("?item=ATL-1&tab=relations")
        expect(history.length).toBe(steps)
    })
})
