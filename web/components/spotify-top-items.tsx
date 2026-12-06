"use client";

import { useEffect, useState, type ReactNode } from "react";
import Image from "next/image";
import { FaSpotify } from "react-icons/fa";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ||
  (typeof window !== "undefined" &&
  ["localhost", "127.0.0.1", "::1"].includes(window.location.hostname)
    ? "http://api.localhost:8080"
    : "https://api.andrearcaina.ca");

type SpotifyItem = {
  name: string;
  url: string;
  imageUrl?: string;
};

type SpotifyTop = {
  artists: SpotifyItem[];
  tracks?: SpotifyItem[];
};

const preferredTrackReleases: Record<string, Pick<SpotifyItem, "url" | "imageUrl">> = {
  "https://open.spotify.com/track/24wT9mkalLcUIDt9rkpYJJ": {
    url: "https://open.spotify.com/track/1qpGMJi0ippCaMUOs7cz2q",
    imageUrl: "https://image-cdn-fa.spotifycdn.com/image/ab67616d00001e024cbc82ffc53e6d7707c2bd7b",
  },
};

export function SpotifyTopItems({
  reading,
  nowPlaying,
}: {
  reading: ReactNode;
  nowPlaying: ReactNode;
}) {
  const [top, setTop] = useState<SpotifyTop | null>();

  useEffect(() => {
    const controller = new AbortController();
    fetch(`${API_BASE_URL}/v1/spotify/top`, { signal: controller.signal })
      .then((response) => response.ok ? response.json() : null)
      .then((data: SpotifyTop | null) => {
        if (!controller.signal.aborted) setTop(data);
      })
      .catch(() => {
        if (!controller.signal.aborted) setTop(null);
      });
    return () => controller.abort();
  }, []);

  const tracks = (top?.tracks ?? []).map((track) => ({
    ...track,
    ...preferredTrackReleases[track.url],
  }));
  const uniqueTracks = Array.from(
    new Map(tracks.map((track) => [track.url, track])).values(),
  );

  return (
    <div className="activity-pair">
      <div className="min-w-0 space-y-3">
        {reading}
        {top && (
          <SpotifyArtwork title="Top artists" detail="Last 4 weeks" items={top.artists} />
        )}
      </div>
      <div className="min-w-0 space-y-3">
        {nowPlaying}
        {uniqueTracks.length > 0 ? (
          <div className="px-3">
            <SpotifyArtwork title="Top tracks played currently" items={uniqueTracks} />
          </div>
        ) : (
          <p role="status" className="px-3 text-xs text-muted-foreground">
            {top === undefined
              ? "Loading Spotify picks…"
              : "Spotify top tracks are currently unavailable."}
          </p>
        )}
      </div>
    </div>
  );
}

function SpotifyArtwork({
  title,
  detail,
  items,
}: {
  title: string;
  detail?: string;
  items: SpotifyItem[];
}) {
  if (!items.length) return null;

  return (
    <section aria-label={title}>
      <div className="mb-2 flex flex-wrap items-baseline justify-between gap-x-2">
        <h3 className="text-sm font-semibold">{title}</h3>
        {detail && <span className="text-xs text-muted-foreground">{detail}</span>}
      </div>
      <ul className="grid grid-cols-4 gap-2 sm:gap-3">
        {items.map((item) => (
          <li key={item.url} className="min-w-0">
            <a
              href={item.url}
              target="_blank"
              rel="noreferrer"
              className="block text-xs transition-colors hover:text-primary"
            >
              <span className="relative block aspect-square bg-muted">
                {item.imageUrl ? (
                  <Image
                    src={item.imageUrl}
                    alt=""
                    fill
                    sizes="(max-width: 700px) 23vw, (max-width: 1200px) 12vw, 128px"
                    className="object-contain"
                  />
                ) : (
                  <FaSpotify aria-hidden="true" className="absolute inset-0 m-auto text-muted-foreground" />
                )}
              </span>
              <span className="mt-1 block break-words">{item.name}</span>
            </a>
          </li>
        ))}
      </ul>
    </section>
  );
}
