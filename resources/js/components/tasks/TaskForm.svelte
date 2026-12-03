<script lang="ts">
    import { useForm } from '@inertiajs/svelte';

    import type { TaskState } from '@/types/task';

    interface Props {
        inputEl?: HTMLInputElement | null;
        defaultState: TaskState;
        onCreated: () => void;
    }

    const MAX_TITLE_LENGTH = 255;

    let { inputEl = $bindable(null), defaultState, onCreated }: Props = $props();

    let focused = $state(false);
    const form = useForm({
        title: '',
        state: 'pending' as TaskState,
    });

    const trimmedLength = $derived(form.title.trim().length);
    const canSubmit = $derived(trimmedLength > 0 && !form.processing);

    function handleSubmit(e: SubmitEvent) {
        e.preventDefault();
        if (!canSubmit) return;

        form.transform((data) => ({
            title: data.title.trim(),
            state: defaultState,
        }));

        form.post('/tasks', {
            preserveScroll: true,
            onSuccess: () => {
                form.reset('title');
                onCreated();
            },
        });
    }
</script>

<form onsubmit={handleSubmit} class="mb-4 sm:mb-5">
    <div
        class="lg-rim relative flex items-center gap-2 rounded-full py-1.5 pl-4 pr-1.5 transition-[box-shadow,background-color] duration-200 focus-within:ring-2 focus-within:ring-[#007AFF]/45 sm:py-1.5 sm:pl-4.5 sm:pr-1.5 {focused
            ? 'lg-control shadow-[0_8px_24px_-8px_rgba(0,122,255,0.22)] dark:shadow-[0_10px_28px_-8px_rgba(10,132,255,0.3)]'
            : 'lg-track'}"
    >
        <input
            bind:this={inputEl}
            type="text"
            maxlength={MAX_TITLE_LENGTH}
            bind:value={form.title}
            onfocus={() => (focused = true)}
            onblur={() => (focused = false)}
            oninput={() => {
                if (form.errors.title) form.clearErrors('title');
            }}
            placeholder="Add a new task…"
            aria-label="New task title"
            class="w-full bg-transparent py-1 text-base text-neutral-900 outline-none transition-colors duration-300 placeholder:text-neutral-500/75 placeholder:select-none sm:text-[15px] dark:text-white dark:placeholder:text-white/40"
        />

        {#if !focused && form.title.length === 0}
            <kbd
                aria-hidden="true"
                class="lg-control lg-rim relative hidden shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium text-neutral-500 transition-colors duration-300 sm:inline-block dark:text-white/55"
            >
                /
            </kbd>
        {/if}

        {#if trimmedLength >= 200}
            <span
                class="shrink-0 text-[11px] tabular-nums {trimmedLength >= MAX_TITLE_LENGTH
                    ? 'text-amber-500 dark:text-amber-400'
                    : 'text-neutral-500 dark:text-white/45'}"
            >
                {trimmedLength}/{MAX_TITLE_LENGTH}
            </span>
        {/if}

        <button
            type="submit"
            disabled={!canSubmit}
            class="lg-glass lg-interactive relative flex h-9 w-9 shrink-0 touch-manipulation items-center justify-center overflow-hidden rounded-full bg-linear-to-b from-[#2997FF] to-[#007AFF] text-white shadow-[0_6px_16px_-3px_rgba(0,122,255,0.5),inset_0_1px_0_rgba(255,255,255,0.48)] transition-[transform,opacity,filter] duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] hover:brightness-105 active:scale-90 disabled:opacity-35 disabled:shadow-none focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/70 sm:h-8.5 sm:w-8.5"
            aria-label="Add task"
        >
            <span aria-hidden="true" class="lg-sheen"></span>
            <span aria-hidden="true" class="lg-conic-outline"></span>
            <svg
                class="relative z-10 h-4 w-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.4"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <path d="M5 12h14" />
                <path d="M12 5v14" />
            </svg>
        </button>
    </div>

    {#if form.errors.title}
        <p role="alert" class="mt-1.5 px-3 text-xs text-red-500 dark:text-red-400">
            {form.errors.title}
        </p>
    {/if}
</form>
