import { useCallback, useEffect, useRef } from 'react';

// How far the reader must go back up before the bar returns.
const threshold = 4;

/**
 * Hides a bar fixed to the top of the screen while the page scrolls down, and slides it back as soon as the reader goes
 * up. It changes the element itself, so that scrolling renders nothing. The element has `data-sliding` while it should
 * move with a transition, and `data-covering` while it hides some of the page.
 */
export function useHidingBar<T extends HTMLElement>() {
    const ref = useRef<T>(null);
    // How much of the bar is above the top of the screen.
    const gone = useRef(0);

    const moveBar = useCallback((next: number, sliding: boolean, scrolled: number) => {
        const bar = ref.current;
        if (!bar) {
            return;
        }

        gone.current = next;
        bar.toggleAttribute('data-sliding', sliding);
        bar.style.transform = `translateY(${-next}px)`;
        bar.toggleAttribute('data-covering', scrolled > next && next < bar.offsetHeight);
    }, []);

    // Without the bounce of iOS past either end of the page.
    const scrollPosition = useCallback(() => {
        const end = document.documentElement.scrollHeight - window.innerHeight;

        return Math.max(0, Math.min(window.scrollY, end));
    }, []);

    useEffect(() => {
        let last = scrollPosition();
        let up = 0;

        function onScroll() {
            const y = scrollPosition();
            const move = y - last;
            const height = ref.current?.offsetHeight ?? 0;
            last = y;
            up = move < 0 ? up - move : 0;

            if (move > 0) {
                // It leaves with the page.
                moveBar(Math.min(height, gone.current + move), false, y);
            } else if (gone.current > 0 && (up > threshold || y === 0)) {
                moveBar(0, true, y);
            } else {
                moveBar(gone.current, ref.current?.hasAttribute('data-sliding') ?? false, y);
            }
        }

        moveBar(0, false, last);
        window.addEventListener('scroll', onScroll, { passive: true });

        return () => window.removeEventListener('scroll', onScroll);
    }, [moveBar, scrollPosition]);

    const show = useCallback(() => {
        if (gone.current > 0) {
            moveBar(0, true, scrollPosition());
        }
    }, [moveBar, scrollPosition]);

    return { ref, show };
}
