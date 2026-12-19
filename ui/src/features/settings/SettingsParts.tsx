// The kit of the settings pages, also used by the settings of projects, accounts and integrations: the layout of a page
// (Section, Summary, Steps, Advanced, More, Notes), states (StatusIcon), its lists (List, Row, Listed …), dialogs (Popup, Fields), inputs, and how
// a change is saved. Each part lives in components/Kit and hooks/useSettings.
import { dayOnly } from "../../shared/lib/dates"

export { count, fieldsOf, useChanges, useRoles } from "./hooks/useSettings"
export {
    Advanced,
    More,
    Notes,
    PageOrCard,
    Section,
    Step,
    Steps,
    Summary,
    type Fact,
} from "./components/Kit/Layout"
export { IconAction, List, Listed, Row, RowButton, RowText } from "./components/Kit/Lists"
export { StatusIcon, type Tone } from "./components/Kit/Status"
export { Fields, Popup } from "./components/Kit/Dialog"
export { CopyField, SwitchRow } from "./components/Kit/Inputs"

/** The day of a date, for a list. Other pages know it by this name. */
export const day = dayOnly
