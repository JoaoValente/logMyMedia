import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup } from '@angular/forms';
import { ExternalService } from '../../services/external.service';
import { StarRatingComponent } from '../star-rating/star-rating.component';

interface Book {
  title: string;
  author: string;
  description: string;
  image: string;
  rating: number;
  seen: boolean;
  seenDate: string;
}

@Component({
  selector: 'app-books',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, StarRatingComponent],
  templateUrl: './books.component.html',
  styleUrls: ['./books.component.css']
})
export class BooksComponent {
  books: Book[] = [];
  bookForm: FormGroup;
  loading = false;
  currentRating = 0;

  constructor(private fb: FormBuilder, private ext: ExternalService) {
    this.bookForm = this.fb.group({
      title: [''],
      author: [''],
      seenDate: [''],
      rating: [0]
    });
  }

  onRatingChange(rating: number) {
    this.currentRating = rating;
    this.bookForm.patchValue({ rating });
  }

  async addBook() {
    this.loading = true;
    const { title, author, seenDate, rating } = this.bookForm.value;
    const descImg = await this.ext.fetchBookDetails(title, author);
    this.books.unshift({
      title,
      author,
      description: descImg.description,
      image: descImg.image,
      rating,
      seen: true,
      seenDate
    });
    this.bookForm.reset({ rating: 0 });
    this.currentRating = 0;
    this.loading = false;
  }
}