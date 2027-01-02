import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@kam/ui"
import { FileQuestion } from "@kam/ui/icons"
import { AppLink } from "../shared/components/AppLink"

/** An address that is no page of kam, inside the frame so the way back is in view. */
export function PageMissing() {
    return (
        <Empty className="my-12">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <FileQuestion />
                </EmptyMedia>
                <EmptyTitle>This page doesn't exist</EmptyTitle>
                <EmptyDescription>
                    The address may be mistyped, or the page has moved.
                </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
                <AppLink className="text-primary-text hover:underline" href="/projects">
                    Back to Projects
                </AppLink>
            </EmptyContent>
        </Empty>
    )
}
