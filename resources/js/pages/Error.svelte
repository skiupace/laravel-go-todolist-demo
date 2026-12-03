<script lang="ts">
    import { Link } from '@inertiajs/svelte';

    import GridBackdrop from '@/components/ui/GridBackdrop.svelte';
    import LiquidGlass from '@/components/ui/LiquidGlass.svelte';
    import LiquidGlassFilters from '@/components/ui/LiquidGlassFilters.svelte';

    interface Props {
        error: {
            status: number;
            message: string;
        };
    }

    let { error }: Props = $props();
</script>

<LiquidGlassFilters />

<div
    class="relative flex min-h-dvh items-center justify-center overflow-hidden bg-[#F5F5F7] px-6 font-sans text-neutral-900 transition-colors duration-300 dark:bg-[#0A0A0C] dark:text-white"
>
    <GridBackdrop />

    <LiquidGlass
        as="main"
        variant="card"
        class="animate-card-enter relative z-10 w-full max-w-sm rounded-[30px]"
        contentClass="flex flex-col items-center px-7 py-8 text-center"
    >
        <LiquidGlass
            variant="control"
            class="mb-4 rounded-full"
            contentClass="px-4 py-1.5 text-lg font-semibold tabular-nums"
        >
            {error.status}
        </LiquidGlass>
        <p class="text-[15px] text-neutral-700 dark:text-white/75">{error.message}</p>
        <Link
            href="/"
            class="lg-glass lg-interactive lg-shadow-control relative mt-6 inline-flex items-center overflow-hidden rounded-full px-4 py-2 text-[13px] font-medium text-[#007AFF] transition-transform duration-150 active:scale-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#007AFF]/70 dark:text-[#64B5FF]"
        >
            <span aria-hidden="true" class="lg-distortion"></span>
            <span aria-hidden="true" class="lg-fill lg-surface-control"></span>
            <span aria-hidden="true" class="lg-hover-aurora"></span>
            <span aria-hidden="true" class="lg-sheen"></span>
            <span aria-hidden="true" class="lg-conic-outline"></span>
            <span class="relative z-10">Back to Tasks</span>
        </Link>
    </LiquidGlass>
</div>
