<template>
    <div class="flex min-h-screen w-full flex-col">
        <!-- REPO HEADER -->
        <header class="border-b border-edge bg-canvas-subtle">
            <div class="mx-auto flex max-w-6xl items-center gap-2 px-4 py-4 sm:px-6">
                <IconBook class="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
                <h1 class="min-w-0 text-xl">
                    <span v-if="repos.length > 1" class="relative inline-block max-w-full align-middle">
                        <select
                            v-model="repo"
                            aria-label="Repository"
                            class="max-w-full cursor-pointer appearance-none truncate rounded-md border border-transparent bg-transparent py-0.5 pr-8 pl-1.5 font-semibold text-accent hover:border-edge hover:bg-btn-hover focus:border-accent focus:outline-none"
                            @change="selectRepo"
                        >
                            <option v-for="r in repos" :key="r" :value="r" class="bg-canvas text-sm font-normal text-fg">{{ repoLabel(r) }}</option>
                        </select>
                        <IconChevronDown class="pointer-events-none absolute top-1/2 right-2 size-4 -translate-y-1/2 text-fg-muted" aria-hidden="true" />
                    </span>
                    <span v-else class="font-semibold text-accent">{{ repoName }}</span>
                </h1>
            </div>
        </header>

        <main class="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6">
            <!-- BREADCRUMB / TITLE -->
            <nav v-if="tag" class="mb-4 text-xl" aria-label="Breadcrumb">
                <a :href="urlWith({ [TAG_PARAM]: null })" class="text-accent hover:underline" @click.prevent="openRelease(null)">Releases</a>
                <span class="mx-1 text-fg-muted">/</span>
                <span class="font-semibold wrap-break-word">{{ tag }}</span>
            </nav>
            <h2 v-else class="mb-4 border-b border-edge-muted pb-2 text-2xl">Releases</h2>

            <div v-if="loading" class="flex items-center gap-3 text-fg-muted">
                <span class="size-4 animate-spin rounded-full border-2 border-edge border-t-accent"></span>
                Loading releases…
            </div>
            <div v-else-if="error" class="rounded-md border border-danger-muted bg-danger-subtle px-4 py-3">Failed to load releases: {{ error }}</div>

            <!-- SINGLE RELEASE (?tag=) -->
            <template v-else-if="tag">
                <ReleaseDetail v-if="selected" :release="selected" :latest="selected === latest" :now="now" />
                <div v-else class="rounded-md border border-edge px-8 py-12 text-center">
                    <IconTag class="mx-auto mb-2 size-6 text-fg-muted" aria-hidden="true" />
                    <p class="text-xl font-semibold">Release not found</p>
                    <p class="mt-1 text-fg-muted">There is no release for <span class="font-mono">{{ tag }}</span>.</p>
                </div>
            </template>

            <div v-else-if="!releases.length" class="rounded-md border border-edge px-8 py-12 text-center">
                <IconTag class="mx-auto mb-2 size-6 text-fg-muted" aria-hidden="true" />
                <p class="text-xl font-semibold">There aren't any releases here</p>
            </div>

            <template v-else>
                <ol>
                    <ReleaseItem
                        v-for="r in releases.slice(0, shownCount)"
                        :key="r.url"
                        :release="r"
                        :latest="r === latest"
                        :now="now"
                        :href="urlWith({ [TAG_PARAM]: r.tag })"
                        @open="openRelease(r.tag)"
                    />
                </ol>

                <div class="flex flex-col items-center gap-3 pt-2">
                    <button
                        v-if="shownCount < releases.length"
                        class="cursor-pointer rounded-md border border-edge bg-btn px-4 py-[5px] font-medium hover:bg-btn-hover"
                        @click="shown += PAGE_SIZE"
                    >
                        Show {{ Math.min(PAGE_SIZE, releases.length - shownCount) }} more
                    </button>
                    <p class="text-xs text-fg-muted">Showing {{ shownCount }} of {{ releases.length }} releases</p>
                </div>
            </template>
        </main>

        <footer class="mx-auto w-full max-w-6xl border-t border-edge-muted px-4 py-6 text-center text-xs text-fg-muted sm:px-6">
            Powered by
            <a href="https://github.com/ben-burwood/released" target="_blank" rel="noopener" class="text-accent hover:underline">released</a>
        </footer>
    </div>
</template>

<script setup lang="ts">
import ReleaseDetail from "@/components/ReleaseDetail.vue";
import ReleaseItem from "@/components/ReleaseItem.vue";
import { SERVER_URL } from "@/main";
import type { Release, Releases } from "@/types/release";
import { computed, onMounted, onUnmounted, ref, watchEffect } from "vue";
import IconBook from "~icons/lucide/book-marked";
import IconChevronDown from "~icons/lucide/chevron-down";
import IconTag from "~icons/lucide/tag";

const PAGE_SIZE = 25;

const REPO_PARAM = "repo";
const TAG_PARAM = "tag";

// The release shown on its own page (?tag=), or "" for the timeline
const tag = ref("");
const selected = computed(() => (tag.value ? releases.value.find((r) => r.tag === tag.value) : undefined));

// Returns the current URL with the given query params set, or removed when null
function urlWith(params: Record<string, string | null>): string {
    const url = new URL(location.href);
    for (const [k, v] of Object.entries(params)) {
        if (v === null) url.searchParams.delete(k);
        else url.searchParams.set(k, v);
    }
    return url.pathname + url.search;
}

// Shows a release on its own page, or the timeline when null, without refetching
function openRelease(t: string | null) {
    history.pushState(null, "", urlWith({ [TAG_PARAM]: t }));
    tag.value = t ?? "";
    window.scrollTo(0, 0);
}

const repos = ref<string[]>([]);
const repo = ref("");
const releases = ref<Release[]>([]);
const loading = ref(true);
const error = ref("");
const shown = ref(PAGE_SIZE);

const repoName = computed(() => repo.value.split("/").pop() ?? "");
// Labels a repo by its name, or by owner/name when another configured repo shares the name
function repoLabel(r: string) {
    const name = r.split("/").pop() ?? r;
    return repos.value.filter((o) => o.split("/").pop()?.toLowerCase() === name.toLowerCase()).length > 1 ? r : name;
}

const shownCount = computed(() => Math.min(shown.value, releases.value.length));

// Latest is the newest full release, falling back to the first listed
const latest = computed(() => releases.value.find((r) => !r.prerelease && !r.draft) ?? releases.value[0]);

// Ticks relative times ("5m ago")
const now = ref(new Date());
const ticker = setInterval(() => (now.value = new Date()), 30_000);

async function getJSON<T>(url: string): Promise<T> {
    const resp = await fetch(url);
    if (!resp.ok) throw new Error((await resp.text()).trim() || resp.statusText);
    return resp.json();
}

// Counts loads, so a slow response for a previously selected repo is dropped
let loadID = 0;

// The ?repo= the current releases were loaded for, so back/forward between releases of one repo doesn't refetch
let loadedRepoParam: string | null = null;

// Loads the releases of ?repo= (owner/name), or of the server's default repo when unset
async function loadReleases() {
    const id = ++loadID;
    const requested = new URLSearchParams(location.search).get(REPO_PARAM) ?? "";
    loadedRepoParam = requested;
    loading.value = true;
    error.value = "";
    releases.value = [];
    shown.value = PAGE_SIZE;
    // Show the requested repo while loading, matched case-insensitively against the configured repos
    repo.value = repos.value.find((r) => r.toLowerCase() === requested.toLowerCase()) ?? requested;
    try {
        const query = requested ? `?${REPO_PARAM}=${encodeURIComponent(requested)}` : "";
        const data = await getJSON<Releases>(`${SERVER_URL}/releases${query}`);
        if (id !== loadID) return;
        repo.value = data.repo;
        releases.value = data.releases;
    } catch (e) {
        if (id !== loadID) return;
        error.value = e instanceof Error ? e.message : String(e);
    }
    loading.value = false;
}

function selectRepo() {
    history.pushState(null, "", urlWith({ [REPO_PARAM]: repo.value, [TAG_PARAM]: null }));
    tag.value = "";
    loadReleases();
}

// Applies the URL after back/forward, refetching only when the repo changed
function onPopState() {
    const params = new URLSearchParams(location.search);
    tag.value = params.get(TAG_PARAM) ?? "";
    if ((params.get(REPO_PARAM) ?? "") !== loadedRepoParam) loadReleases();
}

watchEffect(() => {
    document.title = selected.value ? `${selected.value.name} · ${repoName.value}` : "released";
});

onMounted(async () => {
    window.addEventListener("popstate", onPopState);
    tag.value = new URLSearchParams(location.search).get(TAG_PARAM) ?? "";
    try {
        repos.value = await getJSON<string[]>(`${SERVER_URL}/repos`);
    } catch {
        // The selector is optional; releases still load for ?repo= or the default
    }
    await loadReleases();
});

onUnmounted(() => {
    clearInterval(ticker);
    window.removeEventListener("popstate", onPopState);
});
</script>
