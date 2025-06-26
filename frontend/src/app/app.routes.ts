import { Routes } from '@angular/router';
import { BooksComponent } from './components/books/books.component';
import { SeriesComponent } from './components/series/series.component';
import { CoursesComponent } from './components/courses/courses.component';
import { SearchComponent } from './components/search/search.component';

export const routes: Routes = [
  { path: '', redirectTo: '/search', pathMatch: 'full' },
  { path: 'search', component: SearchComponent },
  { path: 'books', component: BooksComponent },
  { path: 'series', component: SeriesComponent },
  { path: 'courses', component: CoursesComponent }
];
