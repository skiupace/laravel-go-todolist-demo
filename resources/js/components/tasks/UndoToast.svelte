<script lang="ts">
    import { cubicOut } from 'svelte/easing';
    import { fly } from 'svelte/transition';

    import LiquidGlass from '@/components/ui/LiquidGlass.svelte';
    import type { ToastNotice } from '@/types/task';

    interface Props {
        toast: ToastNotice | null;
        onUndo: () => void;
        onDismiss: () => void;
    }

    let { toast, onUndo, onDismiss }: Props = $props();
</script>

{#if toast}
    <div
        role={toast.kind === 'error' ? 'alert' : 'status'}
        aria-live="polite"
        transition:fly={{ y: 20, duration: 240, easing: cubicOut }}
        class="fixed inset-x-3 bottom-[max(1rem,env(safe-area-inset-bottom))] z-50 mx-auto max-w-md sm:inset-x-auto sm:bottom-6 sm:left-1/2 sm:w-max sm:min-w-72 sm:max-w-lg sm:-translate-x-1/2"
    >
        <LiquidGlass
            variant="hud"
            class="w-full rounded-full transition-colors duration-300"
            contentClass="flex w-full items-center justify-between gap-2.5 py-2 pl-4 pr-2 text-[13px] text-neutral-900 sm:gap-3 sm:py-2 sm:pl-4.5 sm:pr-2.5 dark:text-white"
        >
            <div class="flex min-w-0 flex-1 items-center gap-2">
                {#if toast.kind === 'error'}
                    <svg
                        class="h-4 w-4 shrink-0 text-red-500 dark:text-red-400"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                    >
                        <circle cx="12" cy="12" r="10" />
                        <line x1="12" x2="12" y1="8" y2="12" />
                        <line x1="12" x2="12.01" y1="16" y2="16" />
                    </svg>
                {/if}
                <span class="truncate font-medium">{toast.message}</span>
            </div>

            <div class="flex shrink-0 items-center gap-1">
                {#if toast.kind === 'undo' && toast.undo}
                    <button
                        type="button"
                        onclick={onUndo}
                        class="inline-flex shrink-0 touch-manipulation items-center gap-1 rounded-full bg-linear-to-b from-[#2997FF] to-[#007AFF] px-3 py-1.5 text-[12px] font-semibold text-white shadow-[0_4px_12px_-2px_rgba(0,122,255,0.45),inset_0_1px_0_rgba(255,255,255,0.45)] transition-[transform,filter] hover:brightness-105 active:scale-94 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/70 sm:py-1"
                    >
                        <svg
                            class="h-3 w-3"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="2.2"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            aria-hidden="true"
                        >
                            <path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
                            <path d="M3 3v5h5" />
                        </svg>
                        Undo
                    </button>
                {/if}

                <button
                    type="button"
                    onclick={onDismiss}
                    aria-label="Dismiss notification"
                    class="flex h-7 w-7 touch-manipulation items-center justify-center rounded-full text-neutral-500 transition-colors hover:bg-black/6 hover:text-neutral-900 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/60 dark:text-white/55 dark:hover:bg-white/10 dark:hover:text-white"
                >
                    <svg
                        class="h-3.5 w-3.5"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                    >
                        <path d="M18 6 6 18" />
                        <path d="m6 6 12 12" />
                    </svg>
                </button>
            </div>
        </LiquidGlass>
    </div>
{/if}
