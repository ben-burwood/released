<template>
    <!-- Metadata sidebar + release box, as on GitHub's releases page -->
    <li class="grid grid-cols-[minmax(0,1fr)] gap-2 pb-6 md:grid-cols-[10rem_minmax(0,1fr)] md:gap-6">
        <!-- META -->
        <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-fg-muted md:flex-col md:items-start md:gap-2 md:pt-4">
            <span class="inline-flex items-center gap-1.5" :title="dateTitle">
                <IconClock class="size-4 shrink-0" aria-hidden="true" />
                {{ dateLabel }}
            </span>
            <span v-if="release.author" class="inline-flex items-center gap-1.5 font-semibold text-fg">
                <IconUser class="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
                {{ release.author }}
            </span>
            <a :href="href" class="inline-flex min-w-0 items-center gap-1.5 hover:text-accent" title="View release" @click="onClick">
                <IconTag class="size-4 shrink-0" aria-hidden="true" />
                <span class="truncate font-mono text-xs">{{ release.tag }}</span>
            </a>
            <span v-if="release.immutable" class="inline-flex items-center gap-1.5" title="This release's tag and assets can't be changed">
                <IconLock class="size-4 shrink-0" aria-hidden="true" />
                Immutable
            </span>
        </div>

        <!-- BOX -->
        <article class="min-w-0 rounded-md border p-4" :class="cardClass">
            <header class="mb-4 flex items-start justify-between gap-3">
                <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                    <h2 class="text-2xl font-semibold wrap-break-word">
                        <a :href="href" class="hover:text-accent hover:underline" @click="onClick">{{ release.name }}</a>
                    </h2>
                    <span v-if="release.draft" class="label border-fg-muted bg-fg-muted text-canvas">Draft</span>
                    <span v-if="latest" class="label border-success text-success">Latest</span>
                    <span v-if="release.prerelease" class="label border-attention text-attention">Pre-release</span>
                </div>
                <a
                    :href="release.url"
                    target="_blank"
                    rel="noopener"
                    title="View on GitHub"
                    aria-label="View on GitHub"
                    class="grid size-8 shrink-0 place-items-center rounded-md text-fg-muted hover:bg-neutral-muted hover:text-fg"
                >
                    <IconGithub class="size-4" aria-hidden="true" />
                </a>
            </header>
            <div v-if="release.bodyHtml" class="release-body" v-html="release.bodyHtml"></div>
            <p v-else class="text-fg-muted italic">No release notes.</p>
        </article>
    </li>
</template>

<script setup lang="ts">
import type { Release } from "@/types/release";
import { formatDate, formatRelative, formatTime } from "@/utils/format";
import { computed } from "vue";
import IconClock from "~icons/lucide/clock";
import IconLock from "~icons/lucide/lock";
import IconTag from "~icons/lucide/tag";
import IconUser from "~icons/lucide/user";
import IconGithub from "~icons/simple-icons/github";

const props = defineProps<{ release: Release; latest: boolean; now: Date; href: string }>();
const emit = defineEmits<{ open: [] }>();

const cardClass = computed(() => {
    if (props.release.draft) return "border-dashed border-edge bg-canvas-subtle opacity-85";
    if (props.latest) return "border-2 border-brand/50 bg-canvas shadow-md shadow-brand/10";
    return "border-edge bg-canvas";
});

// Opens the release in-app, leaving modified clicks (new tab/window) to the browser
function onClick(e: MouseEvent) {
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    emit("open");
}

const published = computed(() => (props.release.publishedAt ? new Date(props.release.publishedAt) : null));
const dateLabel = computed(() => (published.value ? formatDate(published.value) : "Unpublished"));
const dateTitle = computed(() =>
    published.value ? `${formatDate(published.value)} ${formatTime(published.value)} UTC · ${formatRelative(published.value, props.now)}` : undefined,
);
</script>
