<template>
    <article class="rounded-md border" :class="cardClass">
        <header class="flex items-start justify-between gap-3 border-b border-edge p-4">
            <div class="flex min-w-0 flex-col gap-2">
                <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <h2 class="text-[2rem] leading-tight font-semibold wrap-break-word">{{ release.name }}</h2>
                    <span v-if="release.draft" class="label border-fg-muted bg-fg-muted text-canvas">Draft</span>
                    <span v-if="latest" class="label border-success text-success">Latest</span>
                    <span v-if="release.prerelease" class="label border-attention text-attention">Pre-release</span>
                </div>
                <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-fg-muted">
                    <span v-if="release.author" class="inline-flex items-center gap-1.5 font-semibold text-fg">
                        <IconUser class="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
                        {{ release.author }}
                    </span>
                    <span class="inline-flex items-center gap-1.5">
                        <IconClock class="size-4 shrink-0" aria-hidden="true" />
                        <template v-if="published">
                            {{ formatDate(published) }} {{ formatTime(published) }} UTC · {{ formatRelative(published, now) }}
                        </template>
                        <template v-else>Unpublished</template>
                    </span>
                    <span class="inline-flex items-center gap-1.5">
                        <IconTag class="size-4 shrink-0" aria-hidden="true" />
                        <span class="font-mono text-xs">{{ release.tag }}</span>
                    </span>
                    <span v-if="release.immutable" class="inline-flex items-center gap-1.5" title="This release's tag and assets can't be changed">
                        <IconLock class="size-4 shrink-0" aria-hidden="true" />
                        Immutable
                    </span>
                </div>
            </div>
            <a
                :href="release.url"
                target="_blank"
                rel="noopener"
                class="inline-flex shrink-0 items-center gap-2 rounded-md border border-edge bg-btn px-3 py-[5px] font-medium hover:bg-btn-hover"
            >
                <IconGithub class="size-4" aria-hidden="true" />
                <span class="hidden sm:inline">View on GitHub</span>
            </a>
        </header>
        <div class="p-4">
            <div v-if="release.bodyHtml" class="release-body" v-html="release.bodyHtml"></div>
            <p v-else class="text-fg-muted italic">No release notes.</p>
        </div>
    </article>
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

const props = defineProps<{ release: Release; latest: boolean; now: Date }>();

const cardClass = computed(() => {
    if (props.release.draft) return "border-dashed border-edge bg-canvas-subtle";
    if (props.latest) return "border-2 border-brand/50 bg-canvas shadow-md shadow-brand/10";
    return "border-edge bg-canvas";
});

const published = computed(() => (props.release.publishedAt ? new Date(props.release.publishedAt) : null));
</script>
