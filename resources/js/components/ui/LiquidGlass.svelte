<script lang="ts">
    import type { Snippet } from 'svelte';

    type GlassVariant = 'card' | 'control' | 'hud' | 'pill';

    interface Props {
        as?: 'div' | 'main' | 'button';
        variant?: GlassVariant;
        interactive?: boolean;
        accent?: string | null;
        type?: 'button' | 'submit' | 'reset';
        disabled?: boolean;
        ariaLabel?: string;
        class?: string;
        contentClass?: string;
        onclick?: (e: MouseEvent & { currentTarget: HTMLElement }) => void;
        children: Snippet;
    }

    let {
        as = 'div',
        variant = 'control',
        interactive = false,
        accent = null,
        type = 'button',
        disabled = false,
        ariaLabel,
        class: className = '',
        contentClass = '',
        onclick,
        children,
    }: Props = $props();

    const fillClass = $derived.by(() => {
        switch (variant) {
            case 'card':
                return 'lg-surface-card';
            case 'hud':
                return 'lg-surface-hud';
            case 'pill':
                return 'lg-surface-pill';
            default:
                return 'lg-surface-control';
        }
    });

    const shadowClass = $derived.by(() => {
        switch (variant) {
            case 'card':
                return 'lg-shadow-card';
            case 'hud':
                return 'lg-shadow-hud';
            case 'pill':
                return 'lg-shadow-pill';
            default:
                return 'lg-shadow-control';
        }
    });

    const filterClass = $derived(variant === 'card' ? 'lg-distortion-card' : 'lg-distortion');
</script>

{#if as === 'button'}
    <button
        {type}
        {disabled}
        aria-label={ariaLabel}
        {onclick}
        class="lg-glass group/lg relative overflow-hidden {shadowClass} {interactive
            ? 'lg-interactive'
            : ''} {className}"
    >
        <span aria-hidden="true" class="{filterClass}"></span>
        <span aria-hidden="true" class="lg-fill {fillClass}"></span>
        {#if accent}
            <span aria-hidden="true" class="lg-tint" style="background-color: {accent};"></span>
        {/if}
        {#if interactive}
            <span aria-hidden="true" class="lg-hover-aurora"></span>
        {/if}
        <span aria-hidden="true" class="lg-sheen"></span>
        <span aria-hidden="true" class="lg-conic-outline"></span>
        <span class="relative z-10 flex items-center justify-center {contentClass}">
            {@render children()}
        </span>
    </button>
{:else if as === 'main'}
    <main
        class="lg-glass relative overflow-hidden {shadowClass} {interactive ? 'lg-interactive' : ''} {className}"
    >
        <div aria-hidden="true" class="{filterClass}"></div>
        <div aria-hidden="true" class="lg-fill {fillClass}"></div>
        {#if accent}
            <div aria-hidden="true" class="lg-tint" style="background-color: {accent};"></div>
        {/if}
        <div aria-hidden="true" class="lg-sheen"></div>
        <div aria-hidden="true" class="lg-conic-outline"></div>
        <div class="relative z-10 {contentClass}">
            {@render children()}
        </div>
    </main>
{:else}
    <div
        class="lg-glass relative overflow-hidden {shadowClass} {interactive ? 'lg-interactive' : ''} {className}"
    >
        <div aria-hidden="true" class="{filterClass}"></div>
        <div aria-hidden="true" class="lg-fill {fillClass}"></div>
        {#if accent}
            <div aria-hidden="true" class="lg-tint" style="background-color: {accent};"></div>
        {/if}
        {#if interactive}
            <div aria-hidden="true" class="lg-hover-aurora"></div>
        {/if}
        <div aria-hidden="true" class="lg-sheen"></div>
        <div aria-hidden="true" class="lg-conic-outline"></div>
        <div class="relative z-10 {contentClass}">
            {@render children()}
        </div>
    </div>
{/if}
