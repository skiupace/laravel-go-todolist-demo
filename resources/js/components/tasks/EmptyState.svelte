<script lang="ts">
    import { cubicOut } from 'svelte/easing';
    import { fly } from 'svelte/transition';

    import LiquidGlass from '@/components/ui/LiquidGlass.svelte';
    import type { TaskFilter } from '@/types/task';

    interface Props {
        tab: TaskFilter;
    }

    const EMPTY_STATES: Record<TaskFilter, { title: string; subtitle: string }> = {
        all: {
            title: 'Clear mind, empty list',
            subtitle: 'Press / or type above to capture your next task.',
        },
        pending: {
            title: 'No pending tasks',
            subtitle: 'Everything is either in progress or completed.',
        },
        in_progress: {
            title: 'Nothing in progress',
            subtitle: 'Click the play button on a pending task to start working on it.',
        },
        done: {
            title: 'Nothing completed yet',
            subtitle: 'Check off a task to watch your progress ring fill.',
        },
    };

    let { tab }: Props = $props();

    const empty = $derived(EMPTY_STATES[tab]);
</script>

<div
    in:fly={{ y: 8, duration: 180, easing: cubicOut }}
    class="flex flex-col items-center justify-center px-4 py-10 text-center sm:py-14"
>
    <LiquidGlass
        variant="control"
        class="mb-3.5 h-13 w-13 rounded-2xl transition-colors duration-300"
        contentClass="flex h-full w-full items-center justify-center text-neutral-600 dark:text-white/70"
    >
        {#if tab === 'all'}
            <svg
                class="h-6 w-6"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <path
                    d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z"
                />
                <path d="M20 3v4" />
                <path d="M22 5h-4" />
                <path d="M4 17v2" />
                <path d="M5 18H3" />
            </svg>
        {:else if tab === 'pending'}
            <svg
                class="h-6 w-6"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <circle cx="12" cy="12" r="10" />
                <polyline points="12 6 12 12 16.5 12" />
            </svg>
        {:else if tab === 'in_progress'}
            <svg
                class="h-6 w-6"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <circle cx="12" cy="12" r="10" />
                <path d="m9 12 2 2 4-4" />
            </svg>
        {:else}
            <svg
                class="h-6 w-6"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <path d="M10.1 2.182a10 10 0 0 1 3.8 0" />
                <path d="M13.9 21.818a10 10 0 0 1-3.8 0" />
                <path d="M17.609 3.721a10 10 0 0 1 2.69 2.7" />
                <path d="M2.182 13.9a10 10 0 0 1 0-3.8" />
                <path d="M20.279 17.609a10 10 0 0 1-2.7 2.69" />
                <path d="M21.818 10.1a10 10 0 0 1 0 3.8" />
                <path d="M3.721 6.391a10 10 0 0 1 2.7-2.69" />
                <path d="M6.391 20.279a10 10 0 0 1-2.69-2.7" />
            </svg>
        {/if}
    </LiquidGlass>
    <p class="text-[15px] font-semibold tracking-[-0.01em] text-neutral-900 transition-colors duration-300 dark:text-white">
        {empty.title}
    </p>
    <p class="mt-1 max-w-68 text-[13px] text-neutral-600/85 transition-colors duration-300 dark:text-white/55">
        {empty.subtitle}
    </p>
</div>
