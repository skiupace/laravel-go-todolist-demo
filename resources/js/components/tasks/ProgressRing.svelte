<script lang="ts">
    import LiquidGlass from '@/components/ui/LiquidGlass.svelte';

    interface Props {
        completed: number;
        total: number;
    }

    const SIZE = 42;
    const STROKE = 3.25;
    const RING_RADIUS = (SIZE - STROKE) / 2 - 2;
    const CIRCUMFERENCE = 2 * Math.PI * RING_RADIUS;

    let { completed, total }: Props = $props();

    const progress = $derived(total === 0 ? 0 : completed / total);
    const percentage = $derived(Math.round(progress * 100));
    const allDone = $derived(total > 0 && completed === total);
    const dashoffset = $derived(CIRCUMFERENCE * (1 - progress));
</script>

<div
    role="progressbar"
    aria-valuenow={percentage}
    aria-valuemin={0}
    aria-valuemax={100}
    aria-label={`${completed} of ${total} tasks completed`}
    style="width: {SIZE}px; height: {SIZE}px;"
    class="shrink-0"
>
    <LiquidGlass
        variant="control"
        class="h-full w-full rounded-full transition-colors duration-300"
        contentClass="relative flex h-full w-full items-center justify-center"
    >
        <svg width={SIZE} height={SIZE} class="-rotate-90" aria-hidden="true">
            <defs>
                <linearGradient id="progress-ring-active" x1="0%" y1="0%" x2="100%" y2="100%">
                    <stop offset="0%" stop-color="#38A3FF" />
                    <stop offset="100%" stop-color="#007AFF" />
                </linearGradient>
                <linearGradient id="progress-ring-done" x1="0%" y1="0%" x2="100%" y2="100%">
                    <stop offset="0%" stop-color="#4ADE80" />
                    <stop offset="100%" stop-color="#30D158" />
                </linearGradient>
            </defs>
            <circle
                cx={SIZE / 2}
                cy={SIZE / 2}
                r={RING_RADIUS}
                fill="none"
                class="stroke-black/[0.06] transition-colors duration-300 dark:stroke-white/[0.09]"
                stroke-width={STROKE}
            />
            <circle
                cx={SIZE / 2}
                cy={SIZE / 2}
                r={RING_RADIUS}
                fill="none"
                stroke={allDone ? 'url(#progress-ring-done)' : 'url(#progress-ring-active)'}
                stroke-width={STROKE}
                stroke-linecap="round"
                stroke-dasharray={CIRCUMFERENCE}
                stroke-dashoffset={dashoffset}
                class="transition-[stroke-dashoffset,stroke] duration-500 ease-[cubic-bezier(0.22,1,0.36,1)]"
            />
        </svg>
        <span class="sr-only">{percentage}%</span>
        <span
            aria-hidden="true"
            class="absolute text-[9.5px] font-semibold tracking-tight tabular-nums text-neutral-800 transition-colors duration-300 dark:text-white/90"
        >
            {percentage}%
        </span>
    </LiquidGlass>
</div>
