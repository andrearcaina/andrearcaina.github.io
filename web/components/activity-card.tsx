"use client";

import { useId, useState, type KeyboardEvent } from "react";
import { FiArrowUpRight, FiPause, FiPlay } from "react-icons/fi";
import { GitHubActivity } from "@/components/github-activity";
import { HevySummary } from "@/components/hevy-summary";
import { SpotifyNowPlaying } from "@/components/spotify-now-playing";
import { SpotifyTopItems } from "@/components/spotify-top-items";
import books from "@/data/books.json";

const tabs = [
  { name: "github", label: "open source stuff", Panel: GitHubActivity },
  { name: "lifting", label: "some lifts at the gym", Panel: HevySummary },
  { name: "other", label: "reading and listening", Panel: OtherActivity },
];

export function ActivityCard() {
  const id = useId();
  const [active, setActive] = useState(0);
  const [visited, setVisited] = useState(() => new Set([0]));
  const [paused, setPaused] = useState(false);

  function showTab(index: number) {
    setVisited((previous) =>
      previous.has(index) ? previous : new Set([...previous, index]),
    );
    setActive(index);
  }

  function moveTab(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    let next: number;
    switch (event.key) {
      case "ArrowLeft":
        next = (index + tabs.length - 1) % tabs.length;
        break;
      case "ArrowRight":
        next = (index + 1) % tabs.length;
        break;
      case "Home":
        next = 0;
        break;
      case "End":
        next = tabs.length - 1;
        break;
      default:
        return;
    }
    event.preventDefault();
    showTab(next);
    document.getElementById(`${id}-tab-${next}`)?.focus();
  }

  return (
    <div className="activity-card" data-paused={paused}>
      <p className="mb-4 text-sm text-muted-foreground">just check them out below</p>
      <div className="activity-panels">
        {tabs.map(({ name, Panel }, index) => (
          <div
            key={name}
            id={`${id}-panel-${index}`}
            role="tabpanel"
            data-activity-panel={name}
            aria-labelledby={`${id}-tab-${index}`}
            aria-hidden={index !== active}
            inert={index !== active}
            tabIndex={index === active ? 0 : -1}
          >
            {visited.has(index) && <Panel />}
          </div>
        ))}
      </div>
      <div className="activity-controls">
        <div className="activity-tabs" role="tablist" aria-label="Activity">
          {tabs.map(({ label }, index) => (
            <button
              key={label}
              id={`${id}-tab-${index}`}
              type="button"
              role="tab"
              aria-selected={index === active}
              aria-controls={`${id}-panel-${index}`}
              tabIndex={index === active ? 0 : -1}
              onClick={() => showTab(index)}
              onKeyDown={(event) => moveTab(event, index)}
            >
              {label}
              {index === active && (
                <span
                  aria-hidden="true"
                  className="activity-tab-progress"
                  onAnimationEnd={() => showTab((index + 1) % tabs.length)}
                />
              )}
            </button>
          ))}
        </div>
        <button
          type="button"
          className="activity-rotation-control"
          aria-label={paused ? "Resume activity rotation" : "Pause activity rotation"}
          onClick={() => setPaused((previous) => !previous)}
        >
          {paused ? <FiPlay aria-hidden="true" /> : <FiPause aria-hidden="true" />}
        </button>
      </div>
    </div>
  );
}

function OtherActivity() {
  return (
    <SpotifyTopItems
      reading={
        <ul aria-label="Reading" className="divide-y divide-border">
          {books.map(({ title, href, source }) => (
            <li key={href}>
              <a
                className="flex items-center justify-between gap-3 py-2 text-sm transition-colors hover:text-primary"
                href={href}
                target="_blank"
                rel="noreferrer"
              >
                <span>{title}</span>
                <span className="flex shrink-0 items-center gap-1 text-xs text-muted-foreground">
                  {source}
                  <FiArrowUpRight aria-hidden="true" />
                </span>
              </a>
            </li>
          ))}
        </ul>
      }
      nowPlaying={<SpotifyNowPlaying />}
    />
  );
}
