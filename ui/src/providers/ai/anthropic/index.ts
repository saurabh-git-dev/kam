import type { AIModel } from "../../registry"
import { AnthropicMark } from "../../../shared/components/PlatformMarks"

export default {
    id: "anthropic",
    Icon: AnthropicMark,
    label: "Anthropic",
    rank: 1,
    text: "Claude models. Pilot is made and tested with these.",
    keys: "Create a key in the Claude Console.",
    placeholder: "sk-ant-…",
} satisfies AIModel
