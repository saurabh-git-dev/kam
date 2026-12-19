import { useQuery } from "@tanstack/react-query"
import { showHistoryOptions } from "../../shared/api/hooks/settings"
import { fullText } from "../../shared/lib/dates"
import { Section } from "./components/Kit/Layout"
import { Aside, List, Listed, Row, RowText } from "./components/Kit/Lists"

/** Who changed what in the settings, newest first. */
export function History() {
    const history = useQuery(showHistoryOptions())
    return (
        <Section title="History" about="The last 200 changes in these settings.">
            <Listed list={history} empty={history.data?.length === 0 && "Nothing yet."}>
                {(rows) => (
                    <List label="Changes">
                        {rows.map((one) => (
                            <Row key={one.id}>
                                <RowText title={one.action} about={one.detail} />
                                <Aside>{one.actor}</Aside>
                                <Aside>{fullText(one.at)}</Aside>
                            </Row>
                        ))}
                    </List>
                )}
            </Listed>
        </Section>
    )
}
