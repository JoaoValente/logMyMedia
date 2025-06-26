import { Component, Input, Output, EventEmitter } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-star-rating',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="star-rating" [class.interactive]="interactive">
      <span 
        *ngFor="let star of stars; let i = index" 
        class="star"
        [class.filled]="i < rating"
        [class.hoverable]="interactive"
        (click)="onStarClick(i + 1)"
        (mouseenter)="onStarHover(i + 1)"
        (mouseleave)="onStarLeave()">
        {{ i < (hoverRating || rating) ? '★' : '☆' }}
      </span>
      <span class="rating-text ml-2" *ngIf="showText">{{ rating }}/5</span>
    </div>
  `,
  styles: [`
    .star-rating {
      display: inline-flex;
      align-items: center;
    }
    
    .star {
      font-size: 1.2rem;
      color: #ffc107;
      cursor: default;
      transition: color 0.2s ease;
    }
    
    .star.hoverable {
      cursor: pointer;
    }
    
    .star.hoverable:hover {
      color: #ffb400;
    }
    
    .rating-text {
      font-size: 0.9rem;
      color: #6c757d;
      margin-left: 0.5rem;
    }
  `]
})
export class StarRatingComponent {
  @Input() rating: number = 0;
  @Input() maxStars: number = 5;
  @Input() interactive: boolean = false;
  @Input() showText: boolean = false;
  @Output() ratingChange = new EventEmitter<number>();

  hoverRating: number = 0;
  stars: number[] = [];

  ngOnInit() {
    this.stars = Array(this.maxStars).fill(0).map((_, i) => i + 1);
  }

  onStarClick(rating: number) {
    if (this.interactive) {
      this.rating = rating;
      this.ratingChange.emit(this.rating);
    }
  }

  onStarHover(rating: number) {
    if (this.interactive) {
      this.hoverRating = rating;
    }
  }

  onStarLeave() {
    if (this.interactive) {
      this.hoverRating = 0;
    }
  }
}
