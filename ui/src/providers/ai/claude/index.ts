import type { AIModel } from "../../registry"
import { ClaudeMark } from "../../../shared/components/PlatformMarks"

export default {
    id: "claude",
    Icon: ClaudeMark,
    label: "Claude",
    rank: 1,
    text: "Models of Anthropic. Pilot is made and tested with these.",
    keys: "Create a key in the Claude Console.",
    placeholder: "sk-ant-…",
} satisfies AIModel
