import type { AIModel } from "../../registry"
import { GeminiMark } from "../../../shared/components/PlatformMarks"

export default {
    id: "gemini",
    Icon: GeminiMark,
    label: "Google Gemini",
    rank: 3,
    text: "Gemini models of Google, with a key of the Gemini API.",
    keys: "Create a key in Google AI Studio.",
    placeholder: "AIza…",
} satisfies AIModel
