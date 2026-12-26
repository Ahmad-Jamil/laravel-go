/**
 * A calendar page with one slot confirmed and a pin dropped on it: the
 * directory (find) and the booking (calendar) in one picture.
 */
export default function HeroArt({ className = '' }: { className?: string }) {
    const columns = 7;
    const rows = 5;
    const confirmed = 2 * columns + 3;
    const open = new Set([columns + 1, columns + 5, 3 * columns + 1, 3 * columns + 4, 4 * columns + 2]);

    return (
        <svg viewBox="0 0 400 360" aria-hidden="true" className={className}>
            <rect x="44" y="44" width="320" height="290" rx="20" fill="#e3e9f4" />
            <rect x="24" y="24" width="320" height="290" rx="20" fill="#ffffff" stroke="#d5dbe5" strokeWidth="2" />
            <path d="M24 44a20 20 0 0 1 20-20h280a20 20 0 0 1 20 20v44H24Z" fill="#1e3a8a" />
            <rect x="48" y="46" width="120" height="12" rx="6" fill="#ffffff" opacity="0.9" />
            <rect x="48" y="66" width="72" height="8" rx="4" fill="#ffffff" opacity="0.5" />
            <rect x="96" y="10" width="12" height="30" rx="6" fill="#0f1b2d" />
            <rect x="260" y="10" width="12" height="30" rx="6" fill="#0f1b2d" />

            {Array.from({ length: columns * rows }, (_, index) => {
                const x = 48 + (index % columns) * 40;
                const y = 108 + Math.floor(index / columns) * 40;

                if (index === confirmed) {
                    return (
                        <g key={index} className="slot-confirm">
                            <rect x={x} y={y} width="32" height="32" rx="8" fill="#f2a900" />
                            <path
                                d={`m${x + 9} ${y + 16} 5 5 9-10`}
                                fill="none"
                                stroke="#0f1b2d"
                                strokeWidth="3"
                                strokeLinecap="round"
                                strokeLinejoin="round"
                            />
                        </g>
                    );
                }

                return (
                    <rect
                        key={index}
                        x={x}
                        y={y}
                        width="32"
                        height="32"
                        rx="8"
                        fill={open.has(index) ? '#dbe4f6' : '#eef2f8'}
                    />
                );
            })}

            <g className="pin-drop">
                <ellipse cx="288" cy="318" rx="34" ry="7" fill="#0f1b2d" opacity="0.12" />
                <g transform="translate(224 150) scale(5.4)">
                    <path
                        d="M12 1.5C7.3 1.5 3.5 5.2 3.5 9.8c0 5.9 6.7 11.9 7.6 12.6.5.4 1.3.4 1.8 0 .9-.7 7.6-6.7 7.6-12.6 0-4.6-3.8-8.3-8.5-8.3Z"
                        fill="#1e3a8a"
                        stroke="#ffffff"
                        strokeWidth="0.9"
                    />
                    <path
                        d="m8 10 2.9 2.9L16.2 7.6"
                        fill="none"
                        stroke="#ffffff"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </g>
            </g>
        </svg>
    );
}
