import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup } from '@angular/forms';
import { StarRatingComponent } from '../star-rating/star-rating.component';
import { ExternalService } from '../../services/external.service';

interface SearchResult {
  id: string;
  title: string;
  type: 'book' | 'series' | 'course';
  author?: string;
  platform?: string;
  series?: string;
  description: string;
  image: string;
  rating: number;
  year?: number;
}

@Component({
  selector: 'app-search',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, StarRatingComponent],
  templateUrl: './search.component.html',
  styleUrls: ['./search.component.css']
})
export class SearchComponent {
  searchForm: FormGroup;
  searchResults: SearchResult[] = [];
  loading = false;
  searchPerformed = false;

  constructor(private fb: FormBuilder, private externalService: ExternalService) {
    this.searchForm = this.fb.group({
      query: [''],
      type: ['all']
    });
  }

  async performSearch() {
    const { query, type } = this.searchForm.value;
    if (!query.trim()) return;

    this.loading = true;
    this.searchPerformed = true;

    try {
      this.searchResults = await this.externalService.searchMedia(query, type);
    } catch (error) {
      console.error('Search failed:', error);
      this.searchResults = [];
    } finally {
      this.loading = false;
    }
  }

  getTypeIcon(type: string): string {
    switch (type) {
      case 'book': return '📚';
      case 'series': return '🎬';
      case 'course': return '🎓';
      default: return '📄';
    }
  }

  getTypeBadgeClass(type: string): string {
    switch (type) {
      case 'book': return 'bg-primary';
      case 'series': return 'bg-success';
      case 'course': return 'bg-warning';
      default: return 'bg-secondary';
    }
  }
}
