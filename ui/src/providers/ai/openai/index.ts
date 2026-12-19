import type { AIModel } from "../../registry"
import { OpenAIMark } from "../../../shared/components/PlatformMarks"

export default {
    id: "openai",
    Icon: OpenAIMark,
    label: "OpenAI",
    rank: 2,
    text: "Models of OpenAI.",
    keys: "Create a key on the OpenAI platform.",
    placeholder: "sk-…",
    choosesModel: true,
} satisfies AIModel
