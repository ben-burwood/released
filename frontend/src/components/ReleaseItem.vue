<template>
    <!-- Date column (8rem) + gap (2rem); the timeline runs down the middle of the gap -->
    <li class="relative grid grid-cols-[minmax(0,1fr)] gap-1 pb-6 sm:grid-cols-[8rem_1fr] sm:gap-8">
        <!-- TIMELINE -->
        <span class="absolute top-0 bottom-0 left-36 hidden w-0.5 -translate-x-1/2 bg-mist-400 sm:block"></span>
        <span class="absolute top-4 left-36 hidden size-4 -translate-x-1/2 rounded-full border-3 border-mist-200 ring-2 sm:block" :class="dotClass"></span>

        <!-- DATE -->
        <div class="leading-snug sm:pt-3 sm:text-right">
            <span class="block text-sm font-semibold" :class="release.draft ? 'text-gray-600' : 'text-navy-900'">{{ dateBig }}</span>
            <span v-if="dateSmall" class="block font-mono text-xs text-gray-400">{{ dateSmall }}</span>
        </div>

        <!-- CARD -->
        <article
            class="min-w-0 rounded-xl border px-5 pt-3.5 pb-2"
            :class="cardClass"
        >
            <header class="flex flex-wrap items-start justify-between gap-3">
                <div class="flex flex-col gap-0.5">
                    <a
                        :href="href"
                        class="text-lg font-semibold tracking-tight hover:underline"
                        :class="release.draft ? 'text-gray-600' : 'text-navy-900'"
                        @click="onClick"
                        >{{ release.name }}</a
                    >
                    <span v-if="release.author" class="inline-flex items-center gap-1 text-xs text-gray-600">
                        <IconUser class="size-3.5 shrink-0" aria-hidden="true" />
                        {{ release.author }}
                    </span>
                </div>
                <div class="flex flex-col items-end gap-1">
                    <div class="flex flex-wrap items-center justify-end gap-1.5">
                        <span v-if="latest" :class="BADGE" class="bg-brand-500 text-brand-900">Latest</span>
                        <span v-if="release.draft" :class="BADGE" class="bg-gray-900 text-white">Draft</span>
                        <a
                            :href="href"
                            title="View release"
                            class="inline-flex items-center gap-1 rounded-md border border-mist-200 bg-mist-50 px-2 py-0.5 font-mono text-xs text-navy-700 hover:border-brand-500 hover:text-brand-700"
                            @click="onClick"
                        >
                            <IconTag class="size-3 shrink-0" aria-hidden="true" />
                            {{ release.tag }}
                        </a>
                        <span v-if="release.prerelease" :class="BADGE" class="bg-brand-50 text-brand-700">Pre-release</span>
                    </div>
                    <span v-if="release.immutable" class="inline-flex items-center gap-1 text-xs text-gray-500" title="This release's tag and assets can't be changed">
                        <IconLock class="size-3 shrink-0" aria-hidden="true" />
                        Immutable
                    </span>
                    <a
                        :href="release.url"
                        target="_blank"
                        rel="noopener"
                        title="View on GitHub"
                        aria-label="View on GitHub"
                        class="grid size-7 place-items-center rounded-md text-gray-400 hover:bg-mist-50 hover:text-navy-900"
                    >
                        <IconGithub class="size-4" aria-hidden="true" />
                    </a>
                </div>
            </header>
            <div v-if="release.bodyHtml" class="release-body mt-2.5" v-html="release.bodyHtml"></div>
        </article>
    </li>
</template>

<script setup lang="ts">
import type { Release } from "@/types/release";
import { formatDate, formatRelative, formatTime } from "@/utils/format";
import { computed } from "vue";
import IconLock from "~icons/lucide/lock";
import IconTag from "~icons/lucide/tag";
import IconUser from "~icons/lucide/user";
import IconGithub from "~icons/simple-icons/github";

const props = defineProps<{ release: Release; latest: boolean; now: Date; href: string }>();
const emit = defineEmits<{ open: [] }>();

// Opens the release in-app, leaving modified clicks (new tab/window) to the browser
function onClick(e: MouseEvent) {
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    emit("open");
}

const BADGE = "rounded-full px-2.5 py-0.5 font-mono text-[0.68rem] font-semibold uppercase tracking-wider";

const dotClass = computed(() => {
    if (props.latest) return "bg-brand-500 ring-brand-200";
    if (props.release.draft) return "bg-gray-400 ring-mist-200";
    return "bg-navy-900 ring-mist-400";
});

const cardClass = computed(() => {
    if (props.release.draft) return "border-dashed border-gray-300 bg-gray-100 opacity-85";
    if (props.latest) return "border-2 border-brand-500/50 bg-white shadow-md shadow-brand-500/10";
    return "border-gray-200 bg-white shadow-sm shadow-navy-900/10";
});

const published = computed(() => (props.release.publishedAt ? new Date(props.release.publishedAt) : null));
const dateBig = computed(() => (published.value ? formatDate(published.value) : "—"));
const dateSmall = computed(() => (published.value ? `${formatTime(published.value)} · ${formatRelative(published.value, props.now)}` : ""));
</script>
