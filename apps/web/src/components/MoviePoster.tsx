import { Film } from "lucide-react";

type MoviePosterProps = {
  src?: string;
  title: string;
  className?: string;
};

export function MoviePoster({ src, title, className = "" }: MoviePosterProps) {
  if (!src) {
    return (
      <div className={`flex items-center justify-center bg-slate-800 text-slate-500 ${className}`}>
        <Film className="h-10 w-10" />
      </div>
    );
  }

  return <img className={`object-cover ${className}`} src={src} alt={title} loading="lazy" />;
}
