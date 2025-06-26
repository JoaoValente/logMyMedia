import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup } from '@angular/forms';
import { ExternalService } from '../../services/external.service';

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
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './books.component.html',
  styleUrls: ['./books.component.css']
})
export class BooksComponent {
  books: Book[] = [];
  bookForm: FormGroup;
  loading = false;

  constructor(private fb: FormBuilder, private ext: ExternalService) {
    this.bookForm = this.fb.group({
      title: [''],
      author: [''],
      seenDate: [''],
      rating: [0]
    });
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
    this.loading = false;
  }
}