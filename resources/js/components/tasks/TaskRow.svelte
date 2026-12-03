<script lang="ts">
    import type { Task } from '@/types/task';

    interface Props {
        task: Task;
        onToggleComplete: (task: Task) => void;
        onToggleProgress: (task: Task) => void;
        onUpdateTitle: (task: Task, title: string) => void;
        onDelete: (task: Task) => void;
    }

    const MAX_TITLE_LENGTH = 255;

    let { task, onToggleComplete, onToggleProgress, onUpdateTitle, onDelete }: Props = $props();

    let editing = $state(false);
    let draft = $state('');
    let burstKey = $state(0);
    let editInputEl = $state<HTMLInputElement | null>(null);

    const completed = $derived(task.state === 'done');
    const inProgress = $derived(task.state === 'in_progress');

    $effect(() => {
        if (!editing) {
            draft = task.title;
        }
    });

    $effect(() => {
        if (editing) {
            editInputEl?.focus();
            editInputEl?.select();
        }
    });

    function startEdit() {
        draft = task.title;
        editing = true;
    }

    function handleToggleComplete() {
        if (!completed) burstKey += 1;
        onToggleComplete(task);
    }

    function commitEdit() {
        const trimmed = draft.trim();
        if (trimmed && trimmed !== task.title) {
            onUpdateTitle(task, trimmed);
        } else {
            draft = task.title;
        }
        editing = false;
    }

    function cancelEdit() {
        draft = task.title;
        editing = false;
    }
</script>

<div
    class="group relative flex items-start gap-2.5 rounded-2xl px-2.5 py-2.5 transition-[background-color,box-shadow] duration-250 hover:bg-white/50 hover:shadow-[inset_0_1px_0_rgba(255,255,255,0.75),0_4px_14px_-6px_rgba(15,23,42,0.08)] active:bg-white/65 sm:items-center sm:gap-3 sm:px-3.5 sm:py-3 dark:hover:bg-white/[0.065] dark:hover:shadow-[inset_0_1px_0_rgba(255,255,255,0.12)] dark:active:bg-white/[0.09]"
>
    <button
        type="button"
        onclick={handleToggleComplete}
        aria-label={completed ? `Mark "${task.title}" as pending` : `Mark "${task.title}" as completed`}
        class="relative flex h-8 w-8 shrink-0 touch-manipulation items-center justify-center rounded-full transition-transform active:scale-85 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/65 sm:h-6 sm:w-6"
    >
        {#if burstKey > 0 && completed}
            {#key burstKey}
                <span
                    class="animate-burst-ring pointer-events-none absolute inset-0 rounded-full border-2 border-[#007AFF]"
                ></span>
            {/key}
        {/if}

        <span
            class="flex h-5.5 w-5.5 items-center justify-center rounded-full border-[1.5px] transition-all duration-300 {completed
                ? 'animate-checkbox-pop border-[#007AFF] bg-linear-to-b from-[#2997FF] to-[#007AFF] shadow-[0_3px_10px_-2px_rgba(0,122,255,0.55),inset_0_1px_0_rgba(255,255,255,0.55)]'
                : 'border-black/22 bg-white/45 shadow-[inset_0_1px_2px_rgba(15,23,42,0.06)] dark:border-white/28 dark:bg-white/[0.06] dark:shadow-[inset_0_1px_2px_rgba(0,0,0,0.3)]'}"
        >
            <svg width="12" height="12" viewBox="0 0 12 12" fill="none" aria-hidden="true">
                <path
                    d="M2.5 6.2L4.9 8.6L9.5 3.6"
                    stroke="white"
                    stroke-width="2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-dasharray="12"
                    stroke-dashoffset={completed ? 0 : 12}
                    class="transition-[stroke-dashoffset,opacity] duration-250 ease-[cubic-bezier(0.22,1,0.36,1)] {completed
                        ? 'opacity-100'
                        : 'opacity-0'}"
                />
            </svg>
        </span>
    </button>

    <div class="min-w-0 flex-1 pt-1 sm:pt-0">
        {#if editing}
            <div class="flex items-center gap-1.5">
                <input
                    bind:this={editInputEl}
                    type="text"
                    maxlength={MAX_TITLE_LENGTH}
                    bind:value={draft}
                    onblur={commitEdit}
                    onkeydown={(e) => {
                        if (e.key === 'Enter') commitEdit();
                        if (e.key === 'Escape') cancelEdit();
                    }}
                    aria-label="Edit task title"
                    class="lg-control lg-rim relative w-full rounded-xl px-2.5 py-1 text-base leading-snug text-neutral-900 outline-none ring-2 ring-[#007AFF]/55 transition-colors duration-300 sm:py-0.5 sm:text-[15px] dark:text-white"
                />
                <button
                    type="button"
                    onmousedown={(e) => e.preventDefault()}
                    onclick={commitEdit}
                    class="touch-manipulation rounded-full p-1.5 text-[#007AFF] transition-colors duration-250 hover:bg-[#007AFF]/12 sm:p-1 dark:text-[#409CFF] dark:hover:bg-[#0A84FF]/18"
                    aria-label="Save task title"
                >
                    <svg
                        class="h-4 w-4"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                    >
                        <path d="M20 6 9 17l-5-5" />
                    </svg>
                </button>
                <button
                    type="button"
                    onmousedown={(e) => e.preventDefault()}
                    onclick={cancelEdit}
                    class="touch-manipulation rounded-full p-1.5 text-neutral-500 transition-colors duration-250 hover:bg-black/6 sm:p-1 dark:text-white/55 dark:hover:bg-white/10"
                    aria-label="Cancel editing"
                >
                    <svg
                        class="h-4 w-4"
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
        {:else}
            <div ondblclick={startEdit} role="presentation" class="relative inline-block max-w-full cursor-text select-none">
                <span
                    class="block break-words text-[15px] font-normal leading-snug tracking-[-0.01em] transition-colors duration-300 sm:truncate {completed
                        ? 'text-neutral-400 line-through decoration-[1.5px] sm:no-underline dark:text-white/35'
                        : 'text-neutral-900 dark:text-white/94'}"
                >
                    {task.title}
                </span>
                <span
                    aria-hidden="true"
                    class="pointer-events-none absolute left-0 right-0 top-1/2 hidden h-[1.5px] origin-left -translate-y-1/2 bg-neutral-400 transition-[transform,background-color] duration-280 ease-[cubic-bezier(0.22,1,0.36,1)] sm:block dark:bg-white/35 {completed
                        ? 'scale-x-100'
                        : 'scale-x-0'}"
                ></span>
            </div>

            {#if inProgress}
                <div class="mt-1.5 sm:hidden">
                    <button
                        type="button"
                        onclick={() => onToggleProgress(task)}
                        title="Move back to pending"
                        aria-label={`Move "${task.title}" back to pending`}
                        class="lg-rim relative inline-flex touch-manipulation items-center gap-1.5 rounded-full bg-[#007AFF]/12 px-2.5 py-0.5 text-[11px] font-medium text-[#007AFF] transition-colors duration-250 active:bg-[#007AFF]/20 dark:bg-[#0A84FF]/18 dark:text-[#409CFF]"
                    >
                        <span class="h-1.5 w-1.5 rounded-full bg-current" aria-hidden="true"></span>
                        <span>In Progress</span>
                    </button>
                </div>
            {/if}
        {/if}
    </div>

    {#if !editing}
        <div class="flex shrink-0 items-center">
            {#if inProgress}
                <button
                    type="button"
                    onclick={() => onToggleProgress(task)}
                    title="Move back to pending"
                    aria-label={`Move "${task.title}" back to pending`}
                    class="lg-rim relative hidden shrink-0 items-center gap-1.5 rounded-full bg-[#007AFF]/12 px-2.5 py-1 text-[11px] font-medium text-[#007AFF] transition-colors duration-250 hover:bg-[#007AFF]/18 sm:inline-flex dark:bg-[#0A84FF]/18 dark:text-[#409CFF] dark:hover:bg-[#0A84FF]/26"
                >
                    <span class="h-1.5 w-1.5 rounded-full bg-current" aria-hidden="true"></span>
                    <span>In Progress</span>
                </button>
            {/if}

            <div
                class="ml-1 grid shrink-0 grid-cols-[1fr] opacity-100 transition-[grid-template-columns,margin,opacity] duration-250 ease-[cubic-bezier(0.22,1,0.36,1)] sm:pointer-events-none sm:ml-0 sm:grid-cols-[0fr] sm:opacity-0 sm:group-hover:pointer-events-auto sm:group-hover:ml-1.5 sm:group-hover:grid-cols-[1fr] sm:group-hover:opacity-100 sm:group-focus-within:pointer-events-auto sm:group-focus-within:ml-1.5 sm:group-focus-within:grid-cols-[1fr] sm:group-focus-within:opacity-100"
            >
                <div
                    class="flex min-w-0 items-center gap-0.5 overflow-hidden rounded-full sm:bg-white/60 sm:p-0.5 sm:shadow-[inset_0_1px_0_rgba(255,255,255,0.85),0_2px_8px_-2px_rgba(15,23,42,0.08)] dark:sm:bg-white/[0.08] dark:sm:shadow-[inset_0_1px_0_rgba(255,255,255,0.16)]"
                >
                    {#if task.state === 'pending'}
                        <button
                            type="button"
                            onclick={() => onToggleProgress(task)}
                            title="Mark as in progress"
                            aria-label={`Start "${task.title}"`}
                            class="touch-manipulation rounded-full p-2 text-neutral-500 transition-colors duration-250 hover:bg-[#007AFF]/12 hover:text-[#007AFF] sm:p-1.5 dark:text-white/50 dark:hover:bg-[#0A84FF]/20 dark:hover:text-[#409CFF]"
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
                                <polygon points="6 3 20 12 6 21 6 3" />
                            </svg>
                        </button>
                    {/if}
                    <button
                        type="button"
                        onclick={startEdit}
                        aria-label={`Edit "${task.title}"`}
                        class="touch-manipulation rounded-full p-2 text-neutral-500 transition-colors duration-250 hover:bg-black/6 hover:text-neutral-900 sm:p-1.5 dark:text-white/50 dark:hover:bg-white/12 dark:hover:text-white/95"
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
                            <path
                                d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"
                            />
                            <path d="m15 5 4 4" />
                        </svg>
                    </button>
                    <button
                        type="button"
                        onclick={() => onDelete(task)}
                        aria-label={`Delete "${task.title}"`}
                        class="touch-manipulation rounded-full p-2 text-neutral-500 transition-colors duration-250 hover:bg-red-500/12 hover:text-red-500 sm:p-1.5 dark:text-white/50 dark:hover:bg-red-500/18 dark:hover:text-red-400"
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
                            <path d="M3 6h18" />
                            <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6" />
                            <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2" />
                            <line x1="10" x2="10" y1="11" y2="17" />
                            <line x1="14" x2="14" y1="11" y2="17" />
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    {/if}
</div>
