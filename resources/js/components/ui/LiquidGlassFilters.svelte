<svg
    class="pointer-events-none fixed h-0 w-0 overflow-hidden opacity-0"
    aria-hidden="true"
    focusable="false"
>
    <defs>
        <!-- Adapted from danilofiumi/liquid-glass-svelte (GlassedButton.svelte #lg-dist) -->
        <filter id="lg-dist" x="0%" y="0%" width="100%" height="100%">
            <feTurbulence
                type="fractalNoise"
                baseFrequency="0.008 0.008"
                numOctaves="2"
                seed="92"
                result="noise"
            />
            <feGaussianBlur in="noise" stdDeviation="2" result="blurred" />
            <feDisplacementMap
                in="SourceGraphic"
                in2="blurred"
                scale="180"
                xChannelSelector="R"
                yChannelSelector="G"
            />
        </filter>

        <!-- Gentler curvature profile for full-width sheet containers -->
        <filter id="lg-dist-card" x="0%" y="0%" width="100%" height="100%">
            <feTurbulence
                type="fractalNoise"
                baseFrequency="0.0055 0.0055"
                numOctaves="2"
                seed="92"
                result="noise"
            />
            <feGaussianBlur in="noise" stdDeviation="2.2" result="blurred" />
            <feDisplacementMap
                in="SourceGraphic"
                in2="blurred"
                scale="95"
                xChannelSelector="R"
                yChannelSelector="G"
            />
        </filter>
    </defs>
</svg>
