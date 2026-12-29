import type { ConversationService } from "../../registry"
import { SlackMark } from "../../../shared/components/PlatformMarks"
import { SlackSource } from "./Source"

export default {
    kind: "slack",
    name: "Slack",
    Mark: SlackMark,
    Source: SlackSource,
} satisfies ConversationService
