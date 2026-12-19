import type { AIModel } from "../../registry"
import { OpenRouterMark } from "../../../shared/components/PlatformMarks"
import { productName } from "../../../shared/lib/product"

export default {
    id: "openrouter",
    Icon: OpenRouterMark,
    label: "OpenRouter",
    rank: 3,
    text: "One key for the models of many companies.",
    keys: "Create a key in the OpenRouter settings.",
    placeholder: "sk-or-…",
    choosesModel: true,
    note: `OpenRouter passes questions on to other companies. ${productName} asks it to use only those that do not keep them.`,
} satisfies AIModel
