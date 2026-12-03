import { flushSync } from 'svelte';

const STORAGE_KEY = 'tasks-theme';
let activeTransition: ViewTransition | null = null;

export function getInitialDark(): boolean {
    if (typeof window === 'undefined') return true;
    const saved = window.localStorage.getItem(STORAGE_KEY);
    return saved ? saved === 'dark' : true;
}

export function syncTheme(dark: boolean): void {
    if (typeof document === 'undefined') return;
    document.documentElement.classList.toggle('dark', dark);
    window.localStorage.setItem(STORAGE_KEY, dark ? 'dark' : 'light');
}

export function toggleThemeWithTransition(
    currentDark: boolean,
    onUpdate: (nextDark: boolean) => void,
    originElement?: HTMLElement | null,
): void {
    const nextDark = !currentDark;
    const prefersReducedMotion =
        typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const hasViewTransition = typeof document !== 'undefined' && typeof document.startViewTransition === 'function';

    if (!hasViewTransition || prefersReducedMotion || !originElement) {
        onUpdate(nextDark);
        return;
    }

    const rect = originElement.getBoundingClientRect();
    const x = rect.left + rect.width / 2;
    const y = rect.top + rect.height / 2;
    const endRadius = Math.hypot(Math.max(x, window.innerWidth - x), Math.max(y, window.innerHeight - y));

    const root = document.documentElement;
    root.style.setProperty('--vt-x', `${x}px`);
    root.style.setProperty('--vt-y', `${y}px`);
    root.style.setProperty('--vt-r', `${endRadius}px`);
    root.classList.add('theme-switching');

    const transition = document.startViewTransition(() => {
        flushSync(() => {
            syncTheme(nextDark);
            onUpdate(nextDark);
        });
    });

    activeTransition = transition;
    void transition.finished.finally(() => {
        if (activeTransition === transition) {
            activeTransition = null;
            root.classList.remove('theme-switching');
        }
    });
}
