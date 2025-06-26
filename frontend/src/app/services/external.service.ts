import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, catchError, of } from 'rxjs';

export interface MediaDetails {
  description: string;
  image: string;
  year?: number;
  rating?: number;
  genres?: string[];
}

@Injectable({ providedIn: 'root' })
export class ExternalService {
  private apiBaseUrl = 'http://localhost:3000/api'; // Backend API URL

  constructor(private http: HttpClient) {}

  // Fetch book details from Goodreads via backend
  async fetchBookDetails(title: string, author: string): Promise<MediaDetails> {
    try {
      // In a real implementation, this would call your backend which integrates with Goodreads API
      const response = await this.http.get<MediaDetails>(`${this.apiBaseUrl}/books/details`, {
        params: { title, author }
      }).pipe(
        catchError(() => of(this.getFallbackBookDetails(title, author)))
      ).toPromise();
      
      return response || this.getFallbackBookDetails(title, author);
    } catch (error) {
      return this.getFallbackBookDetails(title, author);
    }
  }

  // Fetch series/movie details from IMDb via backend
  async fetchEpisodeDetails(series: string, title: string): Promise<MediaDetails> {
    try {
      // In a real implementation, this would call your backend which integrates with IMDb API
      const response = await this.http.get<MediaDetails>(`${this.apiBaseUrl}/series/details`, {
        params: { series, episode: title }
      }).pipe(
        catchError(() => of(this.getFallbackSeriesDetails(series, title)))
      ).toPromise();
      
      return response || this.getFallbackSeriesDetails(series, title);
    } catch (error) {
      return this.getFallbackSeriesDetails(series, title);
    }
  }

  // Fetch course details from Udemy/Coursera via backend
  async fetchCourseDetails(title: string, platform: string): Promise<MediaDetails> {
    try {
      // Backend will determine which API to call based on platform
      const response = await this.http.get<MediaDetails>(`${this.apiBaseUrl}/courses/details`, {
        params: { title, platform }
      }).pipe(
        catchError(() => of(this.getFallbackCourseDetails(title, platform)))
      ).toPromise();
      
      return response || this.getFallbackCourseDetails(title, platform);
    } catch (error) {
      return this.getFallbackCourseDetails(title, platform);
    }
  }

  // Search across all media types
  async searchMedia(query: string, type: string = 'all'): Promise<any[]> {
    try {
      const response = await this.http.get<any[]>(`${this.apiBaseUrl}/search`, {
        params: { q: query, type }
      }).pipe(
        catchError(() => of(this.getFallbackSearchResults(query, type)))
      ).toPromise();
      
      return response || this.getFallbackSearchResults(query, type);
    } catch (error) {
      return this.getFallbackSearchResults(query, type);
    }
  }

  // Fallback methods for when APIs are not available
  private getFallbackBookDetails(title: string, author: string): MediaDetails {
    return {
      description: `"${title}" by ${author}. This classic work explores themes of human nature and society. (Fetched from Goodreads or fallback)`,
      image: `https://source.unsplash.com/400x600/?book,${encodeURIComponent(title)}`,
      year: 2020,
      rating: 4.2,
      genres: ['Fiction', 'Literature']
    };
  }

  private getFallbackSeriesDetails(series: string, title: string): MediaDetails {
    return {
      description: `"${title}" from ${series}. An engaging episode with compelling characters and storyline. (Fetched from IMDb or fallback)`,
      image: `https://source.unsplash.com/400x600/?tv,${encodeURIComponent(series)}`,
      year: 2022,
      rating: 4.5,
      genres: ['Drama', 'Thriller']
    };
  }

  private getFallbackCourseDetails(title: string, platform: string): MediaDetails {
    const platformSpecific = platform.toLowerCase().includes('udemy') ? 'Udemy' : 
                            platform.toLowerCase().includes('coursera') ? 'Coursera' : platform;
    
    return {
      description: `"${title}" on ${platformSpecific}. A comprehensive course covering essential topics with practical exercises. (Fetched from ${platformSpecific} API or fallback)`,
      image: `https://source.unsplash.com/400x600/?education,${encodeURIComponent(platform)}`,
      year: 2023,
      rating: 4.3,
      genres: ['Technology', 'Education']
    };
  }

  private getFallbackSearchResults(query: string, type: string): any[] {
    // Mock search results for demonstration
    const results = [
      {
        id: '1',
        title: `Sample Book: ${query}`,
        type: 'book',
        author: 'Sample Author',
        description: 'A sample book result from Goodreads',
        image: 'https://source.unsplash.com/200x300/?book',
        rating: 4,
        year: 2020
      },
      {
        id: '2',
        title: `Sample Series: ${query}`,
        type: 'series',
        series: 'Sample Series',
        description: 'A sample series result from IMDb',
        image: 'https://source.unsplash.com/200x300/?tv',
        rating: 5,
        year: 2021
      },
      {
        id: '3',
        title: `Sample Course: ${query}`,
        type: 'course',
        platform: 'Udemy',
        description: 'A sample course result from Udemy',
        image: 'https://source.unsplash.com/200x300/?education',
        rating: 4,
        year: 2023
      }
    ];

    return results.filter(result => type === 'all' || result.type === type);
  }
}