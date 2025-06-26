import { Component } from '@angular/core';
import { BooksComponent } from './components/books/books.component';
import { SeriesComponent } from './components/series/series.component';
import { CoursesComponent } from './components/courses/courses.component';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [BooksComponent, SeriesComponent, CoursesComponent],
  templateUrl: './app.component.html',
  styleUrls: ['./app.component.css'],
})
export class AppComponent {}