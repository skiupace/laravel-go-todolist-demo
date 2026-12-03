<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { flushSync } from 'svelte';
    import { flip } from 'svelte/animate';
    import { cubicOut } from 'svelte/easing';
    import { fly, scale } from 'svelte/transition';

    import EmptyState from '@/components/tasks/EmptyState.svelte';
    import ProgressRing from '@/components/tasks/ProgressRing.svelte';
    import TaskFilterBar from '@/components/tasks/TaskFilterBar.svelte';
    import TaskForm from '@/components/tasks/TaskForm.svelte';
    import TaskRow from '@/components/tasks/TaskRow.svelte';
    import UndoToast from '@/components/tasks/UndoToast.svelte';
    import GridBackdrop from '@/components/ui/GridBackdrop.svelte';
    import LiquidGlass from '@/components/ui/LiquidGlass.svelte';
    import LiquidGlassFilters from '@/components/ui/LiquidGlassFilters.svelte';
    import { getInitialDark, syncTheme, toggleThemeWithTransition } from '@/lib/theme';
    import type { Task, TaskFilter, TaskState, ToastNotice } from '@/types/task';

    interface Props {
        tasks?: Task[] | null;
    }

    const EMPTY_TASKS: Task[] = [];
    const TOAST_TIMEOUT_MS = 5000;

    function firstErrorMessage(errors: Record<string, string>, fallback: string): string {
        return Object.values(errors)[0] ?? fallback;
    }

    let { tasks: rawServerTasks = null }: Props = $props();

    const serverTasks = $derived(rawServerTasks ?? EMPTY_TASKS);
    let tasks = $state<Task[]>([]);
    let activeTab = $state<TaskFilter>('all');
    let toast = $state<ToastNotice | null>(null);
    let dark = $state(getInitialDark());
    let inputEl = $state<HTMLInputElement | null>(null);
    let toastTimer: ReturnType<typeof setTimeout> | null = null;
    let isTabSwitch = false;

    function selectTab(tab: TaskFilter) {
        if (tab === activeTab) return;

        // Flush pending task mutations first so only items removed by changing tabs skip out-transitions.
        flushSync();
        isTabSwitch = true;
        try {
            flushSync(() => {
                activeTab = tab;
            });
        } finally {
            isTabSwitch = false;
        }
    }

    function listIn(node: Element) {
        if (!isTabSwitch) {
            return { duration: 0 };
        }

        return fly(node, { y: 8, duration: 180, easing: cubicOut });
    }

    function taskOut(node: Element) {
        if (isTabSwitch) {
            return { duration: 0 };
        }

        return scale(node, { start: 0.96, duration: 140, easing: cubicOut });
    }

    function clearToastTimer() {
        if (toastTimer !== null) {
            clearTimeout(toastTimer);
            toastTimer = null;
        }
    }

    function showToast(notice: ToastNotice) {
        clearToastTimer();
        toast = notice;
        toastTimer = setTimeout(() => {
            toast = null;
        }, TOAST_TIMEOUT_MS);
    }

    function dismissToast() {
        clearToastTimer();
        toast = null;
    }

    $effect(() => {
        tasks = serverTasks;
    });

    $effect(() => {
        syncTheme(dark);
    });

    $effect(() => () => clearToastTimer());

    $effect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if (e.metaKey || e.ctrlKey || e.altKey) return;

            const tag = document.activeElement?.tagName;
            if (tag === 'INPUT' || tag === 'TEXTAREA') {
                if (e.key === 'Escape' && document.activeElement === inputEl) {
                    inputEl?.blur();
                }
                return;
            }

            if (e.key === '/') {
                e.preventDefault();
                inputEl?.focus();
            } else if (e.key === '1') {
                selectTab('all');
            } else if (e.key === '2') {
                selectTab('pending');
            } else if (e.key === '3') {
                selectTab('in_progress');
            } else if (e.key === '4') {
                selectTab('done');
            }
        };

        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    });

    const counts = $derived.by<Record<TaskFilter, number>>(() => {
        let pending = 0;
        let inProgress = 0;
        let done = 0;

        for (const task of tasks) {
            if (task.state === 'done') done++;
            else if (task.state === 'in_progress') inProgress++;
            else pending++;
        }

        return {
            all: tasks.length,
            pending,
            in_progress: inProgress,
            done,
        };
    });

    const activeCount = $derived(counts.pending + counts.in_progress);

    const filteredTasks = $derived.by(() => {
        if (activeTab === 'all') return tasks;
        return tasks.filter((t) => t.state === activeTab);
    });

    const newTaskDefaultState = $derived<TaskState>(activeTab === 'in_progress' ? 'in_progress' : 'pending');

    function patchTask(task: Task, payload: Partial<Pick<Task, 'title' | 'state'>>, fallbackError: string) {
        tasks = tasks.map((t) => (t.id === task.id ? { ...t, ...payload } : t));

        router.patch(`/tasks/${task.id}`, payload, {
            preserveScroll: true,
            onError: (errors) => {
                tasks = serverTasks;
                showToast({
                    kind: 'error',
                    message: firstErrorMessage(errors, fallbackError),
                });
            },
        });
    }

    function handleToggleComplete(task: Task) {
        const nextState: TaskState = task.state === 'done' ? 'pending' : 'done';
        patchTask(task, { state: nextState }, 'Could not update task status.');
    }

    function handleToggleProgress(task: Task) {
        const nextState: TaskState = task.state === 'in_progress' ? 'pending' : 'in_progress';
        patchTask(task, { state: nextState }, 'Could not update task status.');
    }

    function handleUpdateTitle(task: Task, title: string) {
        patchTask(task, { title }, 'Could not rename task.');
    }

    function handleDelete(task: Task) {
        tasks = tasks.filter((t) => t.id !== task.id);

        showToast({
            kind: 'undo',
            message: `Deleted “${task.title.slice(0, 28)}${task.title.length > 28 ? '…' : ''}”`,
            undo: { type: 'single', id: task.id },
        });

        router.delete(`/tasks/${task.id}`, {
            preserveScroll: true,
            onError: (errors) => {
                tasks = serverTasks;
                showToast({
                    kind: 'error',
                    message: firstErrorMessage(errors, 'Could not delete task.'),
                });
            },
        });
    }

    function handleClearCompleted() {
        const completedIds = tasks.filter((t) => t.state === 'done').map((t) => t.id);
        if (completedIds.length === 0) return;

        tasks = tasks.filter((t) => t.state !== 'done');

        showToast({
            kind: 'undo',
            message: `Cleared ${completedIds.length} completed ${completedIds.length === 1 ? 'task' : 'tasks'}`,
            undo: { type: 'batch', ids: completedIds },
        });

        router.delete('/tasks/completed', {
            preserveScroll: true,
            onError: (errors) => {
                tasks = serverTasks;
                showToast({
                    kind: 'error',
                    message: firstErrorMessage(errors, 'Could not clear completed tasks.'),
                });
            },
        });
    }

    function handleUndo() {
        if (!toast?.undo) return;
        const action = toast.undo;
        dismissToast();

        const url = action.type === 'single' ? `/tasks/${action.id}/restore` : '/tasks/restore-batch';
        const body = action.type === 'single' ? {} : { ids: action.ids };

        router.post(url, body, {
            preserveScroll: true,
            onError: (errors) => {
                showToast({
                    kind: 'error',
                    message: firstErrorMessage(errors, 'Could not restore task.'),
                });
            },
        });
    }
</script>

<svelte:head>
    <title>{activeCount > 0 ? `Tasks (${activeCount})` : 'Tasks'}</title>
</svelte:head>

<LiquidGlassFilters />

<div
    class="relative flex min-h-dvh w-full items-start justify-center overflow-x-hidden bg-[#F5F5F7] px-3 pt-4 pb-16 font-sans text-neutral-900 transition-colors duration-300 sm:items-center sm:px-4 sm:py-6 dark:bg-[#0A0A0C] dark:text-white"
>
    <GridBackdrop />

    <LiquidGlass
        as="main"
        variant="card"
        class="animate-card-enter relative z-10 w-full max-w-xl rounded-[28px] transition-colors duration-300 sm:rounded-[34px]"
    >
        <div class="p-4 sm:p-7">
            <header class="mb-4 flex items-center justify-between gap-3 sm:mb-6 sm:gap-4">
                <div>
                    <h1 class="text-2xl font-semibold tracking-[-0.03em] leading-tight sm:text-[28px]">Tasks</h1>
                    <p
                        class="mt-0.5 text-[13px] tabular-nums text-neutral-600/85 transition-colors duration-300 dark:text-white/55"
                    >
                        {activeCount} remaining · {counts.done} completed
                    </p>
                </div>

                <div class="flex items-center gap-2.5 sm:gap-3">
                    <ProgressRing completed={counts.done} total={counts.all} />

                    <LiquidGlass
                        as="button"
                        variant="control"
                        interactive
                        ariaLabel={dark ? 'Switch to light theme' : 'Switch to dark theme'}
                        onclick={(e) => toggleThemeWithTransition(dark, (next) => (dark = next), e.currentTarget)}
                        class="h-10.5 w-10.5 touch-manipulation rounded-full text-neutral-800 transition-transform duration-150 active:scale-92 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/70 dark:text-white/90"
                        contentClass="h-full w-full"
                    >
                        <svg
                            aria-hidden="true"
                            class="pointer-events-none absolute h-4 w-4 scale-50 rotate-45 opacity-0 transition-[transform,opacity] duration-250 dark:scale-100 dark:rotate-0 dark:opacity-100"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="2"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                        >
                            <circle cx="12" cy="12" r="4" />
                            <path d="M12 2v2" />
                            <path d="M12 20v2" />
                            <path d="m4.93 4.93 1.41 1.41" />
                            <path d="m17.66 17.66 1.41 1.41" />
                            <path d="M2 12h2" />
                            <path d="M20 12h2" />
                            <path d="m6.34 17.66-1.41 1.41" />
                            <path d="m19.07 4.93-1.41 1.41" />
                        </svg>
                        <svg
                            aria-hidden="true"
                            class="pointer-events-none h-4 w-4 scale-100 rotate-0 opacity-100 transition-[transform,opacity] duration-250 dark:scale-50 dark:-rotate-45 dark:opacity-0"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="2"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                        >
                            <path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
                        </svg>
                    </LiquidGlass>
                </div>
            </header>

            <TaskForm
                bind:inputEl
                defaultState={newTaskDefaultState}
                onCreated={() => {
                    if (activeTab === 'done') selectTab('all');
                }}
            />

            <TaskFilterBar {activeTab} {counts} onChange={selectTab} />

            <div
                class="scrollbar-subtle min-h-48 max-h-[calc(100dvh-18rem)] overflow-y-auto pr-0.5 sm:min-h-56 sm:max-h-[min(23.75rem,calc(100dvh-21rem))]"
            >
                {#if filteredTasks.length === 0}
                    <EmptyState tab={activeTab} />
                {:else}
                    <ul in:listIn class="relative space-y-1">
                        {#each filteredTasks as task (task.id)}
                            <li
                                animate:flip={{ duration: 220, easing: cubicOut }}
                                in:fly={{ y: 10, duration: 180, easing: cubicOut }}
                                out:taskOut
                            >
                                <TaskRow
                                    {task}
                                    onToggleComplete={handleToggleComplete}
                                    onToggleProgress={handleToggleProgress}
                                    onUpdateTitle={handleUpdateTitle}
                                    onDelete={handleDelete}
                                />
                            </li>
                        {/each}
                    </ul>
                {/if}
            </div>

            <footer
                class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-black/[0.06] pt-3.5 text-[12px] text-neutral-600/80 transition-colors duration-300 sm:gap-3 sm:pt-4 dark:border-white/[0.08] dark:text-white/50"
            >
                <span class="sm:hidden">Hold &amp; slide tabs · Tap actions to edit</span>
                <span class="hidden sm:inline">Hold &amp; slide tabs · Double-click to edit · / to add · 1–4 filter</span>

                {#if counts.done > 0}
                    <div transition:scale={{ start: 0.9, duration: 180, easing: cubicOut }}>
                        <LiquidGlass
                            as="button"
                            variant="pill"
                            interactive
                            accent="#007AFF"
                            onclick={handleClearCompleted}
                            class="shrink-0 touch-manipulation rounded-full px-3.5 py-1 text-[12px] font-medium text-[#007AFF] transition-transform duration-150 active:scale-94 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/70 dark:text-[#64B5FF]"
                        >
                            Clear completed ({counts.done})
                        </LiquidGlass>
                    </div>
                {/if}
            </footer>
        </div>
    </LiquidGlass>

    <UndoToast {toast} onUndo={handleUndo} onDismiss={dismissToast} />
</div>
