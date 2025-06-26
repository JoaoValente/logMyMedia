import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup } from '@angular/forms';
import { ExternalService } from '../../services/external.service';
import { StarRatingComponent } from '../star-rating/star-rating.component';


interface Episode {
  title: string;
  series: string;
  description: string;
  image: string;
  rating: number;
  seen: boolean;
  seenDate: string;
}

@Component({
  selector: 'app-series',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, StarRatingComponent],
  templateUrl: './series.component.html',
  styleUrls: ['./series.component.css']
})
export class SeriesComponent {
  episodes: Episode[] = [];
  episodeForm: FormGroup;
  loading = false;
  currentRating = 0;

  constructor(private fb: FormBuilder, private ext: ExternalService) {
    this.episodeForm = this.fb.group({
      title: [''],
      series: [''],
      seenDate: [''],
      rating: [0]
    });
  }

  onRatingChange(rating: number) {
    this.currentRating = rating;
    this.episodeForm.patchValue({ rating });
  }

  async addEpisode() {
    this.loading = true;
    const { title, series, seenDate, rating } = this.episodeForm.value;
    const descImg = await this.ext.fetchEpisodeDetails(series, title);
    this.episodes.unshift({
      title,
      series,
      description: descImg.description,
      image: descImg.image,
      rating,
      seen: true,
      seenDate
    });
    this.episodeForm.reset({ rating: 0 });
    this.currentRating = 0;
    this.loading = false;
  }
}