import Image from "next/image";
import me from "@/data/me.json";

const { education } = me;

export function Education() {
  return (
    <section className="education-note" aria-labelledby="education-heading">
      <p className="section-label">on paper</p>
      <div className="education-copy">
        <div className="flex items-center gap-3">
          <Image
            src={education.logo}
            alt=""
            width={40}
            height={26}
            className="size-10 shrink-0 rounded-md bg-muted object-contain"
          />
          <div>
            <h3 id="education-heading" className="font-medium text-foreground">
              {education.degree}
            </h3>
            <p className="text-primary">{education.institution}</p>
          </div>
        </div>
        <p className="mt-2">
          {education.date} · {education.location}
        </p>
        <p className="mt-4">
          Outside class: {education.involvements.join(" · ")}
        </p>
      </div>
    </section>
  );
}
