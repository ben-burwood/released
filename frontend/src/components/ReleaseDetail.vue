<template>
    <article class="rounded-xl border px-6 pt-5 pb-4" :class="cardClass">
        <header class="flex flex-wrap items-start justify-between gap-4 border-b border-mist-200 pb-4">
            <div class="flex min-w-0 flex-col gap-1">
                <h2 class="text-2xl font-bold tracking-tight wrap-break-word" :class="release.draft ? 'text-gray-600' : 'text-navy-950'">{{ release.name }}</h2>
                <p class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-gray-600">
                    <span class="inline-flex items-center gap-1.5">
                        <IconClock class="size-4 shrink-0" aria-hidden="true" />
                        <template v-if="published">
                            {{ formatDate(published) }} <span class="font-mono text-xs text-gray-400">{{ formatTime(published) }} UTC · {{ formatRelative(published, now) }}</span>
                        </template>
                        <template v-else>Unpublished</template>
                    </span>
                    <span v-if="release.author" class="inline-flex items-center gap-1.5">
                        <IconUser class="size-4 shrink-0" aria-hidden="true" />
                        {{ release.author }}
                    </span>
                </p>
            </div>
            <div class="flex flex-col items-end gap-2">
                <div class="flex flex-wrap items-center justify-end gap-1.5">
                    <span v-if="latest" :class="BADGE" class="bg-brand-500 text-brand-900">Latest</span>
                    <span v-if="release.draft" :class="BADGE" class="bg-gray-900 text-white">Draft</span>
                    <span class="inline-flex items-center gap-1 rounded-md border border-mist-200 bg-mist-50 px-2 py-0.5 font-mono text-xs text-navy-700">
                        <IconTag class="size-3 shrink-0" aria-hidden="true" />
                        {{ release.tag }}
                    </span>
                    <span v-if="release.immutable" class="inline-flex items-center gap-1 text-xs text-gray-500" title="This release's tag and assets can't be changed">
                        <IconLock class="size-3 shrink-0" aria-hidden="true" />
                        Immutable
                    </span>
                    <span v-if="release.prerelease" :class="BADGE" class="bg-brand-50 text-brand-700">Pre-release</span>
                </div>
                <a
                    :href="release.url"
                    target="_blank"
                    rel="noopener"
                    class="inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-sm text-gray-500 hover:bg-mist-50 hover:text-navy-900"
                >
                    <IconGithub class="size-4" aria-hidden="true" />
                    View on GitHub
                </a>
            </div>
        </header>
        <div v-if="release.bodyHtml" class="release-body mt-4" v-html="release.bodyHtml"></div>
        <p v-else class="mt-4 text-sm text-gray-500 italic">No release notes.</p>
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

const BADGE = "rounded-full px-2.5 py-0.5 font-mono text-[0.68rem] font-semibold uppercase tracking-wider";

const cardClass = computed(() => {
    if (props.release.draft) return "border-dashed border-gray-300 bg-gray-100";
    if (props.latest) return "border-2 border-brand-500/50 bg-white shadow-md shadow-brand-500/10";
    return "border-gray-200 bg-white shadow-sm shadow-navy-900/10";
});

const published = computed(() => (props.release.publishedAt ? new Date(props.release.publishedAt) : null));
</script>
