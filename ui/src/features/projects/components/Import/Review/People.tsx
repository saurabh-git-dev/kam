import { Faces } from "../../../../../shared/components/People"
import type { ImportReview } from "../../../hooks/useImportReview"
import { ItemPicker, personOption } from "../../../../items/ItemPickers"
import { plural, type Member, type Preview } from "../types"
import { Matches } from "./Matches"

export function People({
    preview,
    members,
    review,
}: {
    preview: Preview
    members: Member[]
    review: ImportReview
}) {
    const matches = (found: boolean) =>
        preview.people
            .filter((one) => !!one.member === found)
            .map((one) => ({
                id: one.name,
                name: one.name,
                count: [
                    one.items && plural(one.items, "item"),
                    one.comments && plural(one.comments, "comment"),
                ]
                    .filter(Boolean)
                    .join(", "),
                byPilot: review.byPilot.has("person " + one.name),
            }))
    const matched = matches(true)
    return (
        <Matches
            title="People"
            about="Nobody here has these names or emails. Choose who they are, or leave their work unassigned."
            open={matches(false)}
            matched={matched}
            matchedTitle={matched.length + " found in this project"}
        >
            {(one) => {
                const found = preview.people.find((person) => person.name === one.id)?.member
                const id = one.id in review.people ? review.people[one.id] : found
                const member = members.find((person) => person.id === id)
                return (
                    <ItemPicker
                        name="person"
                        title={"Who is " + one.id}
                        search="Find people"
                        disabled={review.confirm.isPending}
                        busy={false}
                        options={[
                            { id: "", text: "Nobody", selected: !member },
                            ...members.map((person) =>
                                personOption(person, person.id === member?.id),
                            ),
                        ]}
                        onChoose={(next) => review.setPerson(one.id, next || null)}
                    >
                        {member && <Faces people={[member]} />}
                        <span className={member ? "truncate" : "text-muted"}>
                            {member?.name ?? "Nobody"}
                        </span>
                    </ItemPicker>
                )
            }}
        </Matches>
    )
}
