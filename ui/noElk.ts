// Mermaid can lay out diagrams with elkjs, which is under the EPL. kam ships only its own way of drawing them, so
// everything in the web app stays under MIT-like licences. A diagram that still needs "elk" shows this as its error.
export default class {
    layout() {
        return Promise.reject(
            new Error("The elk layout is not part of kam. Leave out the layout setting."),
        )
    }
}
