import type { SVGProps } from "react"
import { productName } from "../lib/product"
import { KamMark } from "@kam/ui"

// kam's own marks (R5): royal blue in both themes, never the workspace's accent.

const letters = [
    ["translate(0)", "M138 0 140 1440H416V560L782 1080H1118L728 540L1144 0H790L416 520V0Z"],
    [
        "translate(1044.0)",
        "M440 -30Q324 -30 243.5 14.5Q163 59 121.5 133.5Q80 208 80 298Q80 373 103.0 435.0Q126 497 177.5 544.5Q229 592 316 624Q376 646 459.0 663.0Q542 680 647.0 695.5Q752 711 878 730L780 676Q780 772 734.0 817.0Q688 862 580 862Q520 862 455.0 833.0Q390 804 364 730L118 808Q159 942 272.0 1026.0Q385 1110 580 1110Q723 1110 834.0 1066.0Q945 1022 1002 914Q1034 854 1040.0 794.0Q1046 734 1046 660V0H808V222L842 176Q763 67 671.5 18.5Q580 -30 440 -30ZM498 184Q573 184 624.5 210.5Q676 237 706.5 271.0Q737 305 748 328Q769 372 772.5 430.5Q776 489 776 528L856 508Q735 488 660.0 474.5Q585 461 539.0 450.0Q493 439 458 426Q418 410 393.5 391.5Q369 373 357.5 351.0Q346 329 346 302Q346 265 364.5 238.5Q383 212 417.0 198.0Q451 184 498 184Z",
    ],
    [
        "translate(2150.0)",
        "M1440 0V638Q1440 745 1389.5 804.5Q1339 864 1250 864Q1193 864 1151.0 837.5Q1109 811 1085.5 763.5Q1062 716 1062 654L948 730Q948 841 1000.5 926.0Q1053 1011 1141.5 1058.5Q1230 1106 1338 1106Q1523 1106 1617.5 996.5Q1712 887 1712 710V0ZM138 0V1080H378V722H412V0ZM790 0V638Q790 745 739.5 804.5Q689 864 600 864Q515 864 463.5 805.5Q412 747 412 654L298 734Q298 840 351.0 924.0Q404 1008 493.5 1057.0Q583 1106 694 1106Q821 1106 902.5 1052.0Q984 998 1023.0 908.0Q1062 818 1062 710V0Z",
    ],
] as const

/** The mark and the word kam, in the colour of the text around it. */
export function KamWordmark({ size = 16, ...props }: { size?: number } & SVGProps<SVGSVGElement>) {
    return (
        <svg
            viewBox="0 0 280 100"
            height={size}
            width={size * 2.8}
            role="img"
            aria-label={productName}
            {...props}
        >
            <KamMark size={100} />
            <g fill="currentColor" transform="translate(109 78) scale(0.0385 -0.0385)">
                {letters.map(([move, d]) => (
                    <path key={move} transform={move} d={d} />
                ))}
            </g>
        </svg>
    )
}
