<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { getEpisodeDetails, getEpisodeMetadata, getNextEpisode } from '$lib/api/episode';
	import { loadEpisodeSubtitles } from '$lib/api/episode_subtitles';
	import { getSeasonDetails } from '$lib/api/seasons';
	import { getWatchstateForEpisode } from '$lib/api/watchstate';
	import { auth } from '$lib/auth.svelte';
	import ShowSubtitleSearchOverlay from '$lib/components/overlays/ShowSubtitleSearchOverlay.svelte';
	import VideoPlayer from '$lib/components/VideoPlayer.svelte';
	import VideoPlayer2 from '$lib/components/VideoPlayer2.svelte';
	import ChevronLeftIcon from '$lib/icons/ChevronLeftIcon.svelte';
	import ChevronRightIcon from '$lib/icons/ChevronRightIcon.svelte';
	import HomeIcon from '$lib/icons/HomeIcon.svelte';
	import { setShowWatchstate, shows } from '$lib/shows.svelte';
	import {
		type SeasonInfo,
		type EpisodeInfo,
		type EpisodeMetadataInfo,
		type ShowInfo,
		type SubtitleInfo
	} from '$lib/types/export_types';
	import { onDestroy } from 'svelte';

	const showId = $derived(page.params.showID ?? '');
	const seasonId = $derived(page.params.seasonID ?? '');
	const episodeId = $derived(page.params.episodeID ?? '');
	const backlink = $derived(page.url.searchParams.get('backlink') ?? resolve('/(protected)'));

	var loadingWatchstate = $state(true);
	var almostDone = $state(false);
	let duration = $state(0);
	let currentTime = $state(0);

	var episodeMetadataDetails = $state<EpisodeMetadataInfo | null>(null);
	var showDetails = $state<ShowInfo | null>(null);
	var episodeDetails = $state<EpisodeInfo | null>(null);
	var seasonDetails = $state<SeasonInfo | null>(null);
	var nextEpisode = $state<EpisodeInfo | null>(null);
	let subtitleoverlayopen = $state(false);

	let subtitles = $state<SubtitleInfo[]>([]);

	const streamUrl = $derived(
		`/api/episodes/stream?id=${encodeURIComponent(episodeId)}&token=${encodeURIComponent(auth.token ? auth.token : '')}`
	);
	let logTimer: ReturnType<typeof setInterval> | null = null;
	let lastReportedState: string | null = null;

	async function loadShowDetails() {
		if (!auth.token) return;
		let s = shows.shows.find((x) => x.id == showId);
		if (s) {
			showDetails = s;
		} else {
			showDetails = null;
		}
	}

	async function loadEpisodeDetails() {
		if (!auth.token) return;
		const data = await getEpisodeDetails(auth.token, episodeId);
		episodeDetails = data;
	}

	async function loadSeasonDetails() {
		if (!auth.token) return;
		const data = await getSeasonDetails(auth.token, seasonId);
		seasonDetails = data;
	}

	function stopPlaybackLogging() {
		if (logTimer !== null) {
			clearInterval(logTimer);
			logTimer = null;
		}
	}

	async function logPlaybackStatus() {
		if (loadingWatchstate) {
			return;
		}

		const position = Number(currentTime.toFixed(2));
		const normalizedDuration = Number.isFinite(duration) ? Number(duration.toFixed(2)) : 0;
		const reportedState = `${episodeId}:${position}:${normalizedDuration}`;
		if (reportedState === lastReportedState) return;
		const almostDoneStatus =
			normalizedDuration > 0 && position >= Math.max(normalizedDuration - 180, 0);
		console.log('almost done status:', almostDoneStatus);
		almostDone = almostDoneStatus;

		lastReportedState = reportedState;
		try {
			await setShowWatchstate(showId, seasonId, episodeId, position, duration);
		} catch (e) {
			if (lastReportedState === reportedState) lastReportedState = null;
			console.error(e);
		}
	}

	function finishPlaybackLogging() {
		if (logTimer === null) return;
		stopPlaybackLogging();
		void logPlaybackStatus();
	}

	function startPlaybackLogging() {
		stopPlaybackLogging();
		logPlaybackStatus();
		logTimer = setInterval(logPlaybackStatus, 5000);
	}

	onDestroy(() => {
		stopPlaybackLogging();
	});

	$effect(() => {
		if (!auth.token) {
			return;
		}
		loadingWatchstate = true;
		getWatchstateForEpisode(auth.token, episodeId)
			.then((res) => {
				console.log('watchstate res:', res);
				if (!res.finished) {
					currentTime = res.position;
					loadingWatchstate = false;
				} else {
					alert('already watched');
					loadingWatchstate = false;
				}
			})
			.catch((e) => {
				const m = (e as Error).message;
				if (m == '404') {
					// watchstate does not exist -> user didn't watch this yet so it's okay
					loadingWatchstate = false;
				} else {
					alert(m);
				}
			});
	});

	$effect(() => {
		void episodeId;
		if (!auth.initialized) return;
		if (!auth.token) return;
		loadEpisodeDetails();
	});

	$effect(() => {
		void seasonId;
		if (!auth.initialized) return;
		if (!auth.token) return;
		loadSeasonDetails();
	});

	$effect(() => {
		showId;
		if (!auth.initialized) return;
		if (!auth.token) return;
		loadShowDetails();
	});

	$effect(() => {
		void episodeId;
		almostDone = false;
		nextEpisode = null;
	});

	$effect(() => {
		void episodeDetails;
		void seasonDetails;
		void showId;
		if (!auth.initialized) return;
		if (!auth.token) return;
		if (!seasonDetails) return;
		if (!episodeDetails) return;
		getEpisodeMetadata(auth.token, showId, seasonDetails.number, episodeDetails.number)
			.then((r) => {
				episodeMetadataDetails = r;
			})
			.catch((e) => {
				const m = (e as Error).message;
				alert(m);
			});
		reloadSubtitles();
	});

	$effect(() => {
		if (!auth.token) {
			return;
		}
		if (loadingWatchstate) return;
		if (!almostDone) return;
		if (nextEpisode != null) return;

		console.log('loading next episode!');
		getNextEpisode(auth.token, episodeId)
			.then((r) => {
				console.log('next episode res:', r);
				nextEpisode = r;
			})
			.catch((e) => {
				const m = (e as Error).message;
				console.log(m);
			});
	});

	function reloadSubtitles() {
		if (!auth.token) return;
		loadEpisodeSubtitles(auth.token, episodeId)
			.then((r) => {
				subtitles = r;
			})
			.catch((e) => {
				const m = (e as Error).message;
				alert(m);
			});
	}

	let useNewVideoPlayer = true;
</script>

<main class="grid h-dvh grid-rows-[1fr] overflow-hidden">
	<section class="min-h-0">
		{#if useNewVideoPlayer}
			<VideoPlayer2
				href={streamUrl}
				{backlink}
				title={`${showDetails?.name} - S${seasonDetails?.number}:E${episodeDetails?.number} - ${episodeMetadataDetails?.name}`}
				onplay={startPlaybackLogging}
				onpause={finishPlaybackLogging}
				onended={finishPlaybackLogging}
				{subtitles}
				bind:currentTime
				bind:duration
			>
				{#snippet bottomrightextensions()}
					<button
						class="cursor-pointer"
						onclick={() => {
							subtitleoverlayopen = true;
						}}
					>
						<span class="rounded-full px-2 py-1 text-xs font-medium text-white/85">CC</span>
					</button>
				{/snippet}
				{#snippet overlay()}
					{#if almostDone && nextEpisode != null}
						<a
							href={`${resolve(
								'/(protected)/watch/shows/[showID]/seasons/[seasonID]/episodes/[episodeID]',
								{
									showID: showId,
									seasonID: nextEpisode.season_id,
									episodeID: nextEpisode.id
								}
							)}?backlink=${encodeURI(`${resolve('/(protected)/(user)/shows/[showID]', { showID: showId })}?season=${nextEpisode.season_id}`)}`}
							class="flex h-10 w-60 items-center justify-center gap-2 rounded border border-white/20 bg-black/70 px-4 text-sm text-white backdrop-blur-sm transition hover:bg-black/85"
						>
							Next Episode <ChevronRightIcon />
						</a>
					{/if}
				{/snippet}
			</VideoPlayer2>
		{:else}
			<VideoPlayer
				href={streamUrl}
				onplay={startPlaybackLogging}
				onpause={finishPlaybackLogging}
				onended={finishPlaybackLogging}
				{subtitles}
				bind:currentTime
				bind:duration
			>
				{#snippet topbar()}
					<a
						class="p-2 text-slate-300 no-underline hover:text-white"
						href={resolve('/(protected)')}
					>
						<HomeIcon />
					</a>
					<a
						class="p-2 text-slate-300 no-underline hover:text-white"
						href={resolve('/(protected)/(user)/shows/[showID]', {
							showID: showId
						}) +
							'?season=' +
							seasonId}
					>
						<ChevronLeftIcon />
					</a>
					<span>
						S{seasonDetails?.number}:E{episodeDetails?.number} - {episodeMetadataDetails?.name}
					</span>
				{/snippet}
				{#snippet bottomrightextensions()}
					<button
						class="cursor-pointer"
						onclick={() => {
							subtitleoverlayopen = true;
						}}
					>
						<span class="rounded-full px-2 py-1 text-xs font-medium text-white/85">CC</span>
					</button>
				{/snippet}
				{#snippet overlay()}
					{#if almostDone && nextEpisode != null}
						<a
							href={resolve(
								'/(protected)/watch/shows/[showID]/seasons/[seasonID]/episodes/[episodeID]',
								{
									showID: showId,
									seasonID: nextEpisode.season_id,
									episodeID: nextEpisode.id
								}
							)}
							class="flex h-10 w-60 items-center justify-center gap-2 rounded border border-white/20 bg-black/70 px-4 text-sm text-white backdrop-blur-sm transition hover:bg-black/85"
						>
							Next Episode <ChevronRightIcon />
						</a>
					{/if}
				{/snippet}
			</VideoPlayer>
		{/if}
	</section>
</main>

{#if subtitleoverlayopen && showDetails != null && seasonDetails != null && episodeDetails != null}
	<ShowSubtitleSearchOverlay
		close={() => {
			subtitleoverlayopen = false;
		}}
		show={showDetails}
		season={seasonDetails}
		episode={episodeDetails}
	/>
{/if}
