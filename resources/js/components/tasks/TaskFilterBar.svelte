<script lang="ts">
    import type { TaskFilter } from '@/types/task';

    interface Props {
        activeTab: TaskFilter;
        counts: Record<TaskFilter, number>;
        onChange: (tab: TaskFilter) => void;
    }

    interface TabMetric {
        left: number;
        width: number;
        center: number;
    }

    const TABS: readonly { id: TaskFilter; label: string }[] = [
        { id: 'all', label: 'All' },
        { id: 'pending', label: 'Pending' },
        { id: 'in_progress', label: 'In Progress' },
        { id: 'done', label: 'Done' },
    ];

    const HOLD_DELAY_MS = 110;
    const DRAG_THRESHOLD_PX = 4;
    const SCROLL_CANCEL_PX = 9;
    const EDGE_RUBBER_MAX_PX = 6;

    let { activeTab, counts, onChange }: Props = $props();

    let trackEl = $state<HTMLDivElement | null>(null);
    let tabButtons = $state<(HTMLButtonElement | null)[]>([]);
    let metrics = $state<TabMetric[]>([]);

    let isPressed = $state(false);
    let isDragging = $state(false);
    let dragLeft = $state(0);
    let dragWidth = $state(0);
    let velocityStretch = $state(0);

    let activePointerId: number | null = null;
    let pointerStartX = 0;
    let pointerStartY = 0;
    let lastMoveX = 0;
    let lastMoveTime = 0;
    let grabOffset = 0;
    let didHoldActivate = false;
    let suppressNextClick = false;
    let holdTimer: ReturnType<typeof setTimeout> | null = null;
    let stretchDecayTimer: ReturnType<typeof setTimeout> | null = null;

    const activeIndex = $derived(
        Math.max(
            0,
            TABS.findIndex((t) => t.id === activeTab),
        ),
    );
    const activeMetric = $derived(metrics[activeIndex] ?? { left: 0, width: 0, center: 0 });
    const hasMetrics = $derived(metrics.length === TABS.length && activeMetric.width > 0);
    const lensLeft = $derived(isDragging ? dragLeft : activeMetric.left);
    const lensWidth = $derived(isDragging ? dragWidth : activeMetric.width);

    const lensScaleX = $derived.by(() => {
        if (isDragging) return 1.045 + velocityStretch * 0.085;
        if (isPressed) return 1.04;
        return 1;
    });

    const lensScaleY = $derived.by(() => {
        if (isDragging) return 1.085 - velocityStretch * 0.04;
        if (isPressed) return 1.085;
        return 1;
    });

    function measureMetrics() {
        metrics = TABS.map((_, index) => {
            const btn = tabButtons[index];
            if (!btn) return { left: 0, width: 0, center: 0 };
            const left = btn.offsetLeft;
            const width = btn.offsetWidth;
            return { left, width, center: left + width / 2 };
        });
    }

    function toTrackX(clientX: number): number {
        if (!trackEl) return 0;
        const rect = trackEl.getBoundingClientRect();
        const scaleX = trackEl.offsetWidth > 0 ? rect.width / trackEl.offsetWidth : 1;
        return (clientX - rect.left) / scaleX;
    }

    function nearestTabIndex(x: number): number {
        if (metrics.length === 0) return activeIndex;

        let bestIndex = activeIndex;
        let bestDist = Infinity;

        for (let i = 0; i < metrics.length; i++) {
            const m = metrics[i];
            if (x >= m.left && x <= m.left + m.width) {
                return i;
            }
            const dist = Math.abs(x - m.center);
            if (dist < bestDist) {
                bestDist = dist;
                bestIndex = i;
            }
        }

        return bestIndex;
    }

    function computeInterpolatedLens(rawCenter: number): { left: number; width: number; clampedCenter: number } {
        const first = metrics[0];
        const last = metrics[metrics.length - 1];
        if (!first || !last) return { left: 0, width: 0, clampedCenter: rawCenter };

        let clampedCenter = rawCenter;
        if (rawCenter < first.center) {
            clampedCenter = first.center - Math.min(EDGE_RUBBER_MAX_PX, (first.center - rawCenter) * 0.22);
        } else if (rawCenter > last.center) {
            clampedCenter = last.center + Math.min(EDGE_RUBBER_MAX_PX, (rawCenter - last.center) * 0.22);
        }

        const bounded = Math.min(last.center, Math.max(first.center, rawCenter));
        let width = first.width;

        for (let i = 0; i < metrics.length - 1; i++) {
            const a = metrics[i];
            const b = metrics[i + 1];
            if (bounded >= a.center && bounded <= b.center) {
                const span = b.center - a.center;
                const t = span > 0 ? (bounded - a.center) / span : 0;
                width = a.width + (b.width - a.width) * t;
                break;
            }
            if (i === metrics.length - 2 && bounded >= b.center) {
                width = b.width;
            }
        }

        return {
            left: clampedCenter - width / 2,
            width,
            clampedCenter,
        };
    }

    function clearTimers() {
        if (holdTimer !== null) {
            clearTimeout(holdTimer);
            holdTimer = null;
        }
        if (stretchDecayTimer !== null) {
            clearTimeout(stretchDecayTimer);
            stretchDecayTimer = null;
        }
    }

    function cleanupInteraction() {
        clearTimers();
        if (typeof window !== 'undefined') {
            window.removeEventListener('pointermove', handleWindowPointerMove);
            window.removeEventListener('pointerup', handleWindowPointerUp);
            window.removeEventListener('pointercancel', handleWindowPointerCancel);
        }
        activePointerId = null;
        isPressed = false;
        isDragging = false;
        velocityStretch = 0;
        didHoldActivate = false;
    }

    function updateDragFromPointer(clientX: number, timeStamp: number) {
        if (metrics.length !== TABS.length) return;

        const localX = toTrackX(clientX);
        const dt = Math.max(8, timeStamp - lastMoveTime);
        const speed = Math.abs(localX - lastMoveX) / dt;
        velocityStretch = Math.min(1, speed * 0.75);
        lastMoveX = localX;
        lastMoveTime = timeStamp;

        if (stretchDecayTimer !== null) clearTimeout(stretchDecayTimer);
        stretchDecayTimer = setTimeout(() => {
            velocityStretch = 0;
        }, 65);

        // Smoothly pull grabOffset toward zero so dragging from another tab centers the lens under the finger.
        grabOffset *= 0.86;
        if (Math.abs(grabOffset) < 0.5) grabOffset = 0;

        const { left, width, clampedCenter } = computeInterpolatedLens(localX - grabOffset);
        dragLeft = left;
        dragWidth = width;

        const nextTab = TABS[nearestTabIndex(clampedCenter)];
        if (nextTab && nextTab.id !== activeTab) {
            onChange(nextTab.id);
        }
    }

    function handlePointerDown(e: PointerEvent) {
        if (e.pointerType === 'mouse' && e.button !== 0) return;
        if (!trackEl || activePointerId !== null) return;

        measureMetrics();
        if (metrics.length !== TABS.length) return;

        activePointerId = e.pointerId;
        pointerStartX = e.clientX;
        pointerStartY = e.clientY;
        lastMoveX = toTrackX(e.clientX);
        lastMoveTime = e.timeStamp;
        didHoldActivate = false;
        suppressNextClick = false;

        const current = metrics[activeIndex];
        const insideActivePill =
            current && lastMoveX >= current.left && lastMoveX <= current.left + current.width;
        grabOffset = insideActivePill ? lastMoveX - current.center : 0;

        const pressedTab = TABS[nearestTabIndex(lastMoveX)];
        holdTimer = setTimeout(() => {
            holdTimer = null;
            if (activePointerId === null) return;
            isPressed = true;
            didHoldActivate = true;
            if (pressedTab && pressedTab.id !== activeTab && !isDragging) {
                onChange(pressedTab.id);
            }
        }, HOLD_DELAY_MS);

        window.addEventListener('pointermove', handleWindowPointerMove);
        window.addEventListener('pointerup', handleWindowPointerUp);
        window.addEventListener('pointercancel', handleWindowPointerCancel);
    }

    function handleWindowPointerMove(e: PointerEvent) {
        if (e.pointerId !== activePointerId) return;

        const dx = e.clientX - pointerStartX;
        const dy = e.clientY - pointerStartY;

        if (!isDragging) {
            // Abort horizontal tracking if the user clearly intends to scroll vertically.
            if (Math.abs(dy) > SCROLL_CANCEL_PX && Math.abs(dy) > Math.abs(dx)) {
                cleanupInteraction();
                return;
            }

            if (Math.abs(dx) >= DRAG_THRESHOLD_PX || didHoldActivate) {
                if (holdTimer !== null) {
                    clearTimeout(holdTimer);
                    holdTimer = null;
                }
                isPressed = true;
                isDragging = true;
                dragLeft = activeMetric.left;
                dragWidth = activeMetric.width;
                updateDragFromPointer(e.clientX, e.timeStamp);
            }
            return;
        }

        updateDragFromPointer(e.clientX, e.timeStamp);
    }

    function handleWindowPointerUp(e: PointerEvent) {
        if (e.pointerId !== activePointerId) return;

        const localX = toTrackX(e.clientX);
        const targetIndex = nearestTabIndex(isDragging ? localX - grabOffset : localX);
        const targetTab = TABS[targetIndex];

        if (targetTab && targetTab.id !== activeTab) {
            onChange(targetTab.id);
        }

        cleanupInteraction();

        // Pointer-up already committed selection, so ignore the trailing click from mouse/touch.
        suppressNextClick = true;
        setTimeout(() => {
            suppressNextClick = false;
        }, 0);
    }

    function handleWindowPointerCancel(e: PointerEvent) {
        if (e.pointerId !== activePointerId) return;
        cleanupInteraction();
    }

    function handleTabClick(tab: TaskFilter) {
        if (suppressNextClick) {
            suppressNextClick = false;
            return;
        }
        onChange(tab);
    }

    function handleKeyDown(e: KeyboardEvent) {
        if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'Home' && e.key !== 'End') return;

        e.preventDefault();
        let nextIndex = activeIndex;
        if (e.key === 'ArrowRight') nextIndex = (activeIndex + 1) % TABS.length;
        else if (e.key === 'ArrowLeft') nextIndex = (activeIndex - 1 + TABS.length) % TABS.length;
        else if (e.key === 'Home') nextIndex = 0;
        else nextIndex = TABS.length - 1;

        onChange(TABS[nextIndex].id);
        tabButtons[nextIndex]?.focus();
    }

    $effect(() => {
        // Re-measure when counts change width or viewport resizes.
        void counts;
        void activeTab;
        measureMetrics();
    });

    $effect(() => {
        if (!trackEl || typeof ResizeObserver === 'undefined') return;
        const observer = new ResizeObserver(() => measureMetrics());
        observer.observe(trackEl);
        return () => observer.disconnect();
    });

    $effect(() => () => cleanupInteraction());
</script>

<div
    bind:this={trackEl}
    role="tablist"
    tabindex="-1"
    aria-label="Filter tasks by status"
    onpointerdown={handlePointerDown}
    onkeydown={handleKeyDown}
    class="lg-track lg-rim relative mb-4 flex touch-pan-y select-none items-center rounded-full p-1 transition-colors duration-300 focus:outline-none sm:mb-5 sm:grid sm:grid-cols-4"
>
    {#if hasMetrics}
        <span
            aria-hidden="true"
            style="width: {lensWidth}px; transform: translate3d({lensLeft}px, 0, 0) scale({lensScaleX}, {lensScaleY});"
            class="lg-glass pointer-events-none absolute inset-y-1 left-0 z-0 origin-center overflow-hidden rounded-full will-change-transform {isPressed ||
            isDragging
                ? 'lg-interactive lg-shadow-lens-lifted'
                : 'lg-shadow-control'} {isDragging
                ? 'transition-shadow duration-150'
                : 'transition-[transform,width,box-shadow] duration-240 ease-[cubic-bezier(0.22,1.18,0.36,1)]'}"
        >
            <span aria-hidden="true" class="lg-distortion"></span>
            <span
                aria-hidden="true"
                class="lg-fill {isPressed || isDragging ? 'lg-lens-lifted' : 'lg-lens'}"
            ></span>
            <span aria-hidden="true" class="lg-sheen"></span>
            <span aria-hidden="true" class="lg-conic-outline"></span>
        </span>
    {/if}

    {#each TABS as tab, index (tab.id)}
        {@const selected = activeTab === tab.id}
        <button
            bind:this={tabButtons[index]}
            type="button"
            role="tab"
            aria-selected={selected}
            onclick={() => handleTabClick(tab.id)}
            class="relative z-10 flex flex-auto items-center justify-center gap-1 whitespace-nowrap rounded-full px-1.5 py-2 text-[11px] font-medium transition-colors duration-250 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/70 sm:flex-initial sm:gap-1.5 sm:px-2 sm:text-[13px] {selected
                ? 'text-neutral-950 dark:text-white'
                : 'text-neutral-600/85 hover:text-neutral-900 dark:text-white/55 dark:hover:text-white/85'}"
        >
            <span>{tab.label}</span>
            <span
                class="rounded-full px-1.5 py-0.5 text-[10px] font-semibold leading-none tabular-nums transition-colors duration-250 sm:text-[11px] {selected
                    ? 'bg-black/[0.07] text-neutral-800 dark:bg-white/18 dark:text-white'
                    : 'bg-black/[0.045] text-neutral-500 dark:bg-white/[0.07] dark:text-white/45'}"
            >
                {counts[tab.id]}
            </span>
        </button>
    {/each}
</div>
